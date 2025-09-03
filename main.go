package main

import (
	"bytes"
	"csi-project/csi"
	"csi-project/plotter"
	"csi-project/serial_handler"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/AlecAivazis/survey/v2"
)

var (
	imgMutex sync.RWMutex
	imgBytes []byte
)

const (
	baudRate       = 921600 // ESP32 코드에 설정된 Baud Rate
	plotUpdateRate = 50     // 몇 개의 타임스텝마다 플롯을 업데이트할지 결정
	maxHistory     = 500    // 플롯에 표시할 최대 타임스텝 수
)

func main() {
	// 웹 서버 시작
	go startWebServer()

	// 사용 가능한 시리얼 포트 검색 및 사용자 선택
	ports, err := serial_handler.ListAvailablePorts()
	if err != nil {
		log.Fatalf("시리얼 포트 검색 실패: %v", err)
	}

	selectedPort := ""
	portPrompt := &survey.Select{
		Message: "ESP32가 연결된 시리얼 포트를 선택하세요:",
		Options: ports,
	}
	if err := survey.AskOne(portPrompt, &selectedPort); err != nil {
		log.Fatalf("포트 선택 중 오류 발생: %v", err)
	}

	// 데이터 타입 선택
	selectedDataType := ""
	dataTypePrompt := &survey.Select{
		Message: "표시할 데이터 타입을 선택하세요:",
		Options: []string{"Magnitude", "Phase"},
	}
	if err := survey.AskOne(dataTypePrompt, &selectedDataType); err != nil {
		log.Fatalf("데이터 타입 선택 중 오류 발생: %v", err)
	}

	// 선택된 포트 열기
	port, err := serial_handler.OpenPort(selectedPort, baudRate)
	if err != nil {
		log.Fatalf("포트를 열 수 없습니다: %v", err)
	}
	defer port.Close()

	// 스펙토그램 데이터 저장소 초기화
	spectrogram := plotter.NewSpectrogramData(maxHistory)

	// Ctrl+C와 같은 종료 신호를 처리하기 위한 설정
	setupGracefulShutdown()

	log.Println("CSI 데이터 수신을 시작합니다. 종료하려면 Ctrl+C를 누르세요.")
	log.Printf("웹 브라우저에서 http://localhost:8080 를 열어 실시간 스펙토그램을 확인하세요.")

	var timeStepCounter int
	for {
		buffer := make([]byte, csi.CsiDataLength)
		// 정확히 256 바이트를 읽을 때까지 대기
		_, err := io.ReadFull(port, buffer)
		if err != nil {
			if err == io.EOF {
				log.Println("시리얼 포트 연결이 끊어졌습니다.")
				break
			}
			log.Fatalf("시리얼 포트 읽기 오류: %v", err)
		}

		// byte 슬라이스를 int8 슬라이스로 변환
		int8Buffer := make([]int8, csi.CsiDataLength)
		for i, b := range buffer {
			int8Buffer[i] = int8(b)
		}

		// 선택된 데이터 타입에 따라 데이터 분할
		var dataToPlot []int8
		subcarrierCount := csi.CsiDataLength / 2
		if selectedDataType == "Magnitude" {
			dataToPlot = int8Buffer[:subcarrierCount]
		} else { // Phase
			dataToPlot = int8Buffer[subcarrierCount:]
		}

		// 스펙토그램에 데이터 추가
		spectrogram.AddTimestamp(dataToPlot)
		timeStepCounter++

		// 주기적으로 이미지 업데이트
		if timeStepCounter%plotUpdateRate == 0 {
			go updateImage(spectrogram)
		}
	}
}

func updateImage(s *plotter.SpectrogramData) {
	var buf bytes.Buffer
	if err := s.GenerateImage(&buf); err != nil {
		log.Printf("이미지 생성 오류: %v", err)
		return
	}

	imgMutex.Lock()
	imgBytes = buf.Bytes()
	imgMutex.Unlock()
}

func startWebServer() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})
	http.HandleFunc("/spectrogram.png", func(w http.ResponseWriter, r *http.Request) {
		imgMutex.RLock()
		defer imgMutex.RUnlock()

		if imgBytes == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(imgBytes)))
		w.Write(imgBytes)
	})

	log.Fatal(http.ListenAndServe(":8080", nil))
}

// setupGracefulShutdown는 Ctrl+C 신호를 감지하여 프로그램을 안전하게 종료합니다.
func setupGracefulShutdown() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-
c
		fmt.Println("\n종료 신호 수신. 프로그램을 종료합니다...")
		os.Exit(0)
	}()
}
