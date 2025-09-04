package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/mattn/go-runewidth"
	"github.com/nsf/termbox-go"
	"go.bug.st/serial"
)

// --- CSI 데이터 구조체 ---

// CSISubcarrier 는 단일 부반송파의 파싱된 정보를 저장합니다.
type CSISubcarrier struct {
	Imaginary int     `json:"-"` // 원본 허수부 값 (JSON에서 제외)
	Real      int     `json:"-"` // 원본 실수부 값 (JSON에서 제외)
	Magnitude float64 `json:"magnitude"`
	Phase     float64 `json:"phase"`
}

// CSIPacket 는 하나의 CSI 데이터 패킷 전체 정보를 담습니다.
type CSIPacket struct {
	RSSI        int             `json:"rssi"`
	Rate        int             `json:"rate"`
	Subcarriers []CSISubcarrier `json:"subcarriers"`
}

// --- 웹 서버를 위한 전역 상태 ---

var (
	// latestPacket 은 가장 최근에 수신 및 파싱된 CSI 패킷을 저장합니다.
	latestPacket CSIPacket
	// packetMutex 는 동시 접근으로부터 latestPacket을 보호합니다.
	packetMutex sync.RWMutex
)

// --- 시리얼 포트 선택 UI (기존 코드) ---

func getSerialPorts() ([]string, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, err
	}
	if len(ports) == 0 {
		return nil, fmt.Errorf("사용 가능한 시리얼 포트를 찾을 수 없습니다")
	}
	return ports, nil
}

func tbPrint(x, y int, fg, bg termbox.Attribute, msg string) {
	for _, c := range msg {
		termbox.SetCell(x, y, c, fg, bg)
		x += runewidth.RuneWidth(c)
	}
}

func redrawUI(ports []string, selected int) {
	termbox.Clear(termbox.ColorDefault, termbox.ColorDefault)
	tbPrint(0, 0, termbox.ColorWhite, termbox.ColorDefault, "ESP32의 시리얼 포트를 선택하세요:")
	tbPrint(0, 1, termbox.ColorCyan, termbox.ColorDefault, "이동: ↑/↓, 선택: Enter, 종료: Esc")
	for i, port := range ports {
		fg, bg := termbox.ColorDefault, termbox.ColorDefault
		if i == selected {
			fg = termbox.ColorBlack
			bg = termbox.ColorWhite
		}
		tbPrint(0, i+3, fg, bg, fmt.Sprintf("  > %s", port))
	}
	termbox.Flush()
}

func selectPortInteractive(ports []string) (string, error) {
	err := termbox.Init()
	if err != nil {
		return "", err
	}
	defer termbox.Close()

	selectedIndex := 0
	for {
		redrawUI(ports, selectedIndex)
		switch ev := termbox.PollEvent(); ev.Type {
		case termbox.EventKey:
			switch ev.Key {
			case termbox.KeyArrowUp:
				if selectedIndex > 0 {
					selectedIndex--
				} else {
					selectedIndex = len(ports) - 1
				}
			case termbox.KeyArrowDown:
				if selectedIndex < len(ports)-1 {
					selectedIndex++
				} else {
					selectedIndex = 0
				}
			case termbox.KeyEnter:
				return ports[selectedIndex], nil
			case termbox.KeyEsc, termbox.KeyCtrlC:
				return "", fmt.Errorf("사용자에 의해 선택이 취소되었습니다")
			}
		case termbox.EventError:
			return "", ev.Err
		}
	}
}

// --- CSI 데이터 파싱 및 처리 ---

// parseCSI 함수는 ESP32의 CSI 로그 문자열 블록을 파싱하여 CSIPacket 슬라이스로 반환합니다.
func parseCSI(logData string) ([]CSIPacket, error) {
	var packets []CSIPacket
	var currentPacket *CSIPacket

	// 메타데이터와 데이터 라인을 찾기 위한 정규 표현식
	metaRegex := regexp.MustCompile(`CSI len=\d+, rssi=(-?\d+), rate=(\d+)`)
	dataRegex := regexp.MustCompile(`num values: \d+ \[(.*)\]`)

	scanner := bufio.NewScanner(strings.NewReader(logData))
	for scanner.Scan() {
		line := scanner.Text()
		if matches := metaRegex.FindStringSubmatch(line); len(matches) == 3 {
			rssi, _ := strconv.Atoi(matches[1])
			rate, _ := strconv.Atoi(matches[2])
			currentPacket = &CSIPacket{RSSI: rssi, Rate: rate}
		} else if matches := dataRegex.FindStringSubmatch(line); len(matches) == 2 && currentPacket != nil {
			numberStrings := strings.Fields(matches[1])
			var numbers []int
			for _, s := range numberStrings {
				// 이전 숫자에 붙어 있을 수 있는 음수 처리
				s = strings.Replace(s, "-", " -", -1)
				cleanFields := strings.Fields(s)
				for _, field := range cleanFields {
					num, err := strconv.Atoi(field)
					if err == nil {
						numbers = append(numbers, num)
					}
				}
			}

			for i := 0; i+1 < len(numbers); i += 2 {
				imaginary, real := numbers[i], numbers[i+1]
				magnitude := math.Sqrt(float64(real*real + imaginary*imaginary))
				phase := math.Atan2(float64(imaginary), float64(real))
				subcarrier := CSISubcarrier{imaginary, real, magnitude, phase}
				currentPacket.Subcarriers = append(currentPacket.Subcarriers, subcarrier)
			}
			packets = append(packets, *currentPacket)
			currentPacket = nil
		}
	}
	return packets, scanner.Err()
}

// readFromPort 함수는 시리얼 포트에서 데이터를 읽어 CSI 패킷으로 파싱하고,
// 전역 변수인 latestPacket을 업데이트합니다.
func readFromPort(portName string) {
	mode := &serial.Mode{
		BaudRate: 921600, // ESP32의 BaudRate에 맞춰 설정
	}
	port, err := serial.Open(portName, mode)
	if err != nil {
		log.Fatalf("포트 열기 실패 (%s): %v", portName, err)
	}
	defer port.Close()

	log.Printf("'%s' 포트에 성공적으로 연결되었습니다. CSI 데이터 수신 대기 중...\n", portName)

	scanner := bufio.NewScanner(port)
	var logBlock strings.Builder
	metaRegex := regexp.MustCompile(`CSI len=`)

	for scanner.Scan() {
		line := scanner.Text()

		// 새 CSI 블록의 시작
		if metaRegex.MatchString(line) {
			// 이전 블록의 내용이 있다면 먼저 파싱
			if logBlock.Len() > 0 {
				packets, err := parseCSI(logBlock.String())
				if err == nil && len(packets) > 0 {
					packetMutex.Lock()
					latestPacket = packets[0] // 가장 최근 패킷 저장
					packetMutex.Unlock()
				}
				logBlock.Reset()
			}
		}
		logBlock.WriteString(line + "\n")
	}

	if err := scanner.Err(); err != nil {
		log.Printf("시리얼 포트 읽기 오류: %v", err)
	}
}

// --- 웹 서버 핸들러 ---

// serveHTML 함수는 index.html 파일을 서빙합니다.
func serveHTML(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// serveData 함수는 크기(magnitude) 또는 위상(phase) 데이터 요청을 처리합니다.
func serveData(w http.ResponseWriter, r *http.Request, dataType string) {
	packetMutex.RLock()
	defer packetMutex.RUnlock()

	if len(latestPacket.Subcarriers) == 0 {
		http.Error(w, "아직 수신된 CSI 데이터가 없습니다", http.StatusNotFound)
		return
	}

	data := make([]float64, len(latestPacket.Subcarriers))
	for i, sc := range latestPacket.Subcarriers {
		if dataType == "mag" {
			data[i] = sc.Magnitude
		} else if dataType == "pha" {
			data[i] = sc.Phase
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}

// --- 메인 함수 ---

func main() {
	// 1. 시리얼 포트 선택
	ports, err := getSerialPorts()
	if err != nil {
		fmt.Printf("시리얼 포트를 가져오는 중 오류 발생: %v\n", err)
		os.Exit(1)
	}

	selectedPort, err := selectPortInteractive(ports)
	if err != nil {
		fmt.Printf("\n프로그램을 종료합니다: %v\n", err)
		os.Exit(0)
	}
	fmt.Printf("\n선택된 포트: '%s'\n", selectedPort)

	// 2. 백그라운드에서 포트 읽기 시작
	go readFromPort(selectedPort)

	// 3. 웹 서버 설정 및 시작
	http.HandleFunc("/", serveHTML)
	http.HandleFunc("/mag", func(w http.ResponseWriter, r *http.Request) {
		serveData(w, r, "mag")
	})
	http.HandleFunc("/pha", func(w http.ResponseWriter, r *http.Request) {
		serveData(w, r, "pha")
	})

	serverAddr := "localhost:8080"
	log.Printf("웹 서버 시작. 브라우저에서 http://%s 주소를 여세요.\n", serverAddr)
	if err := http.ListenAndServe(serverAddr, nil); err != nil {
		log.Fatalf("서버 시작 실패: %v", err)
	}
}
