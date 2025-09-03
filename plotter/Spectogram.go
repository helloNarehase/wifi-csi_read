package plotter

import (
	"io"
	"log"
	"sync"

	"gonum.org/v1/plot"
	"gonum.org/v1/plot/palette"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
)

// SpectrogramData는 스펙토그램 데이터를 저장하고 gonum/plot의 Grid 인터페이스를 구현합니다.
// 동시 접근을 막기 위해 RWMutex를 사용합니다.
type SpectrogramData struct {
	mu         sync.RWMutex
	data       [][]float64 // 데이터 매트릭스: [timestep][subcarrier]
	maxHistory int         // 저장할 최대 시간 스텝 수
}

// NewSpectrogramData는 SpectrogramData 구조체의 새 인스턴스를 생성합니다.
func NewSpectrogramData(maxHistory int) *SpectrogramData {
	return &SpectrogramData{
		data:       make([][]float64, 0),
		maxHistory: maxHistory,
	}
}

// AddTimestamp는 새로운 CSI 데이터(시간 스텝)를 추가합니다.
// 오래된 데이터는 maxHistory에 따라 제거됩니다.
func (s *SpectrogramData) AddTimestamp(csiData []int8) {
	s.mu.Lock()
	defer s.mu.Unlock()

	floatData := make([]float64, len(csiData))
	for i, v := range csiData {
		floatData[i] = float64(v)
	}

	s.data = append(s.data, floatData)

	// 기록이 최대치를 초과하면 가장 오래된 데이터를 삭제합니다.
	if len(s.data) > s.maxHistory {
		s.data = s.data[1:]
	}
}

// Dims는 그리드의 차원 (열, 행)을 반환합니다.
// 열(Columns) = 시간 스텝, 행(Rows) = 부반송파(subcarrier)
func (s *SpectrogramData) Dims() (c, r int) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.data) == 0 {
		return 0, 0
	}
	return len(s.data), len(s.data[0])
}

// Z는 (c, r) 위치의 데이터 값을 반환합니다.
func (s *SpectrogramData) Z(c, r int) float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data[c][r]
}

// X는 c번째 열의 좌표를 반환합니다.
func (s *SpectrogramData) X(c int) float64 {
	return float64(c)
}

// Y는 r번째 행의 좌표를 반환합니다.
func (s *SpectrogramData) Y(r int) float64 {
	return float64(r)
}

// GenerateImage는 현재 데이터로 스펙토그램 이미지를 생성하여 주어진 io.Writer에 씁니다.
func (s *SpectrogramData) GenerateImage(w io.Writer) error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if len(s.data) == 0 {
		log.Println("데이터가 없어 이미지를 생성할 수 없습니다.")
		return nil
	}

	p := plot.New()
	p.Title.Text = "CSI Spectrogram"
	p.X.Label.Text = "Time Step"
	p.Y.Label.Text = "Subcarrier Index"

	// 색상 팔레트 설정
	pal := palette.Heat(12, 1)

	heatmap := plotter.NewHeatMap(s, pal)
	p.Add(heatmap)

	// 이미지 데이터를 io.Writer에 씁니다.
	wc, err := p.WriterTo(8*vg.Inch, 4*vg.Inch, "png")
	if err != nil {
		return err
	}
	_, err = wc.WriteTo(w)
	return err
}