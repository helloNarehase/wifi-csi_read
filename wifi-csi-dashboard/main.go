package main

import (
	"fmt"
	"image/color"
	"math"
	"math/rand"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"gonum.org/v1/plot"
	"gonum.org/v1/plot/plotter"
	"gonum.org/v1/plot/vg"
	"gonum.org/v1/plot/vg/draw"
	"gonum.org/v1/plot/vg/vgimg"
)

// CustomTheme implements a dark theme
type CustomTheme struct{}

func (t CustomTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		return color.RGBA{0x12, 0x14, 0x16, 0xff}
	case theme.ColorNameForeground:
		return color.RGBA{0xff, 0xff, 0xff, 0xff}
	case theme.ColorNameButton, theme.ColorNameInputBackground:
		return color.RGBA{0x2c, 0x31, 0x35, 0xff}
	default:
		return theme.DefaultTheme().Color(name, variant)
	}
}

func (t CustomTheme) Font(style fyne.TextStyle) fyne.Resource {
	return theme.DefaultTheme().Font(style)
}

func (t CustomTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return theme.DefaultTheme().Icon(name)
}

func (t CustomTheme) Size(name fyne.ThemeSizeName) float32 {
	return theme.DefaultTheme().Size(name)
}

// PlotData represents plot metadata
type PlotData struct {
	PlotType int
	PlotID   int
}

// WiFiCSIDashboard main struct
type WiFiCSIDashboard struct {
	app    fyne.App
	window fyne.Window
	plots  []PlotData
}

func NewWiFiCSIDashboard() *WiFiCSIDashboard {
	d := &WiFiCSIDashboard{
		app:   app.NewWithID("wifi-csi-dashboard"),
		plots: make([]PlotData, 0),
	}
	d.app.Settings().SetTheme(&CustomTheme{})
	d.window = d.app.NewWindow("DataVis - Wi-Fi CSI Data Visualization")
	d.window.Resize(fyne.NewSize(1200, 800))
	d.window.CenterOnScreen()
	return d
}

func (d *WiFiCSIDashboard) createHeader() *fyne.Container {
	logo := widget.NewLabel("⬛")
	logo.TextStyle = fyne.TextStyle{Bold: true}
	title := widget.NewLabel("DataVis")
	title.TextStyle = fyne.TextStyle{Bold: true}
	logoContainer := container.NewHBox(logo, title)

	navButtons := []*widget.Button{
		widget.NewButton("Home", func() {}),
		widget.NewButton("Data", func() {}),
		widget.NewButton("Settings", func() {}),
		widget.NewButton("?", d.showHelp),
	}
	objects := make([]fyne.CanvasObject, len(navButtons))
	for i, v := range navButtons {
		objects[i] = v
	}
	return container.NewBorder(nil, nil, logoContainer, container.NewHBox(objects...))
}

func (d *WiFiCSIDashboard) createMainContent() fyne.CanvasObject {
	mainTitle := widget.NewLabel("Wi-Fi CSI Data Visualization")
	mainTitle.TextStyle = fyne.TextStyle{Bold: true}
	subtitle := widget.NewRichTextFromMarkdown(`
Explore Wi-Fi Channel State Information (CSI) data through interactive visualizations.
Click any subplot to expand it for a detailed view.`)

	gridTitle := widget.NewLabel("Data Grid")
	gridTitle.TextStyle = fyne.TextStyle{Bold: true}
	plotGrid := d.createVisualizationGrid()

	content := container.NewVBox(
		container.NewVBox(mainTitle, subtitle),
		widget.NewSeparator(),
		gridTitle,
		plotGrid,
	)
	return container.NewScroll(content)
}

func (d *WiFiCSIDashboard) createVisualizationGrid() *fyne.Container {
	rows := make([]*fyne.Container, 6)
	for i := 0; i < 6; i++ {
		cols := make([]fyne.CanvasObject, 6)
		for j := 0; j < 6; j++ {
			plotID := i*6 + j
			plotType := plotID % 4
			d.plots = append(d.plots, PlotData{PlotType: plotType, PlotID: plotID})

			plotImg := d.createSamplePlotImage(plotType, plotID, 150, 100)
			plotBtn := widget.NewButton("", func(id int) func() { return func() { d.expandPlot(id) } }(plotID))
			plotBtn.Resize(fyne.NewSize(150, 100))
			cols[j] = container.NewStack(plotBtn, plotImg)
		}
		rows[i] = container.NewHBox(cols...)
	}

	objects := make([]fyne.CanvasObject, len(rows))
	for i, v := range rows {
		objects[i] = v
	}
	return container.NewVBox(objects...)
}

func (d *WiFiCSIDashboard) createSamplePlotImage(plotType, plotID, width, height int) *canvas.Image {
	p := plot.New()
	p.BackgroundColor = color.RGBA{0x2c, 0x31, 0x35, 0xff}
	rand.Seed(int64(plotID))

	switch plotType {
	case 0:
		d.createAmplitudePlot(p)
	case 1:
		d.createPhasePlot(p)
	case 2:
		d.createFrequencyPlot(p)
	case 3:
		d.createScatterPlot(p)
	}

	p.X.Tick.Marker = plot.ConstantTicks([]plot.Tick{})
	p.Y.Tick.Marker = plot.ConstantTicks([]plot.Tick{})
	p.X.Label.Text = ""
	p.Y.Label.Text = ""

	img := vgimg.New(vg.Length(width), vg.Length(height))
	dc := draw.New(img)
	p.Draw(dc)

	fyneImg := canvas.NewImageFromImage(img.Image())
	fyneImg.FillMode = canvas.ImageFillContain
	fyneImg.Resize(fyne.NewSize(float32(width), float32(height)))
	return fyneImg
}

func (d *WiFiCSIDashboard) createAmplitudePlot(p *plot.Plot) {
	pts := make(plotter.XYs, 50)
	for i := range pts {
		pts[i].X = float64(i)
		pts[i].Y = rand.Float64() * 100
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color.RGBA{0x00, 0xff, 0xff, 0xff}
	p.Add(line)
}

func (d *WiFiCSIDashboard) createPhasePlot(p *plot.Plot) {
	pts := make(plotter.XYs, 100)
	for i := range pts {
		x := float64(i) * 0.1
		pts[i].X = x
		pts[i].Y = math.Sin(x+rand.Float64()*2*math.Pi) * math.Exp(-x/10)
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color.RGBA{0x00, 0xff, 0xff, 0xff}
	p.Add(line)
}

func (d *WiFiCSIDashboard) createFrequencyPlot(p *plot.Plot) {
	pts := make(plotter.XYs, 50)
	for i := range pts {
		pts[i].X = float64(i)
		pts[i].Y = rand.Float64() * 50
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color.RGBA{0xff, 0xa5, 0x00, 0xff}
	p.Add(line)
}

func (d *WiFiCSIDashboard) createScatterPlot(p *plot.Plot) {
	pts := make(plotter.XYs, 50)
	for i := range pts {
		pts[i].X = rand.NormFloat64()
		pts[i].Y = rand.NormFloat64()
	}
	scatter, err := plotter.NewScatter(pts)
	if err != nil {
		return
	}
	scatter.Color = color.RGBA{0xff, 0x14, 0x93, 0xff}
	p.Add(scatter)
}

func (d *WiFiCSIDashboard) expandPlot(plotID int) {
	expandWindow := d.app.NewWindow(fmt.Sprintf("CSI Data Plot #%d", plotID+1))
	expandWindow.Resize(fyne.NewSize(800, 600))

	plotType := plotID % 4
	plotInfo := widget.NewLabel(fmt.Sprintf("Detailed view of Plot #%d\nType: %s", plotID+1, d.getPlotTypeName(plotType)))
	plotInfo.Alignment = fyne.TextAlignCenter

	plotImg := d.createDetailedPlot(plotType, plotID)
	content := container.NewBorder(plotInfo, nil, nil, nil, container.NewCenter(plotImg))
	expandWindow.SetContent(content)
	expandWindow.Show()
}

func (d *WiFiCSIDashboard) getPlotTypeName(plotType int) string {
	names := []string{"Amplitude Heatmap", "Phase Plot", "Frequency Response", "Scatter Plot"}
	if plotType >= 0 && plotType < len(names) {
		return names[plotType]
	}
	return "Unknown"
}

func (d *WiFiCSIDashboard) createDetailedPlot(plotType, plotID int) *canvas.Image {
	p := plot.New()
	p.BackgroundColor = color.RGBA{0x12, 0x14, 0x16, 0xff}
	rand.Seed(int64(plotID))

	switch plotType {
	case 0:
		p.Title.Text = fmt.Sprintf("CSI Amplitude Heatmap #%d", plotID+1)
		p.X.Label.Text = "Subcarrier Index"
		p.Y.Label.Text = "Time Index"
		d.createDetailedAmplitudePlot(p)
	case 1:
		p.Title.Text = fmt.Sprintf("CSI Phase Response #%d", plotID+1)
		p.X.Label.Text = "Time (s)"
		p.Y.Label.Text = "Phase (radians)"
		d.createDetailedPhasePlot(p)
	case 2:
		p.Title.Text = fmt.Sprintf("CSI Frequency Response #%d", plotID+1)
		p.X.Label.Text = "Frequency (MHz)"
		p.Y.Label.Text = "Magnitude"
		d.createDetailedFrequencyPlot(p)
	case 3:
		p.Title.Text = fmt.Sprintf("CSI Complex Plane #%d", plotID+1)
		p.X.Label.Text = "Real Part"
		p.Y.Label.Text = "Imaginary Part"
		d.createDetailedScatterPlot(p)
	}

	img := vgimg.New(10*vg.Inch, 8*vg.Inch)
	dc := draw.New(img)
	p.Draw(dc)

	fyneImg := canvas.NewImageFromImage(img.Image())
	fyneImg.FillMode = canvas.ImageFillContain
	fyneImg.Resize(fyne.NewSize(800, 600))
	return fyneImg
}

func (d *WiFiCSIDashboard) createDetailedAmplitudePlot(p *plot.Plot) {
	pts := make(plotter.XYs, 500)
	for i := range pts {
		pts[i].X = float64(i)
		pts[i].Y = rand.Float64() * 100
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color.RGBA{0x00, 0xff, 0xff, 0xff}
	p.Add(line, plotter.NewGrid())
}

func (d *WiFiCSIDashboard) createDetailedPhasePlot(p *plot.Plot) {
	cleanPts := make(plotter.XYs, 1000)
	noisyPts := make(plotter.XYs, 1000)
	for i := range cleanPts {
		x := float64(i) * 0.01
		cleanVal := math.Sin(x+rand.Float64()*2*math.Pi) * math.Exp(-x/10)
		cleanPts[i].X = x
		cleanPts[i].Y = cleanVal
		noisyPts[i].X = x
		noisyPts[i].Y = cleanVal + rand.NormFloat64()*0.1
	}

	cleanLine, err := plotter.NewLine(cleanPts)
	if err != nil {
		return
	}
	cleanLine.Color = color.RGBA{0xff, 0xff, 0xff, 0xff}
	noisyLine, err := plotter.NewLine(noisyPts)
	if err != nil {
		return
	}
	noisyLine.Color = color.RGBA{0x00, 0xff, 0xff, 0x80}
	p.Add(noisyLine, cleanLine, plotter.NewGrid())
	p.Legend.Add("Clean Signal", cleanLine)
	p.Legend.Add("Noisy Signal", noisyLine)
}

func (d *WiFiCSIDashboard) createDetailedFrequencyPlot(p *plot.Plot) {
	pts := make(plotter.XYs, 1000)
	for i := range pts {
		pts[i].X = float64(i) * 0.05
		pts[i].Y = rand.Float64() * 50
	}
	line, err := plotter.NewLine(pts)
	if err != nil {
		return
	}
	line.Color = color.RGBA{0xff, 0xa5, 0x00, 0xff}
	p.Add(line, plotter.NewGrid())
}

func (d *WiFiCSIDashboard) createDetailedScatterPlot(p *plot.Plot) {
	pts := make(plotter.XYs, 500)
	for i := range pts {
		pts[i].X = rand.NormFloat64()
		pts[i].Y = rand.NormFloat64()
	}
	scatter, err := plotter.NewScatter(pts)
	if err != nil {
		return
	}
	scatter.Color = color.RGBA{0xff, 0x14, 0x93, 0xff}
	scatter.Radius = vg.Points(3)
	p.Add(scatter, plotter.NewGrid())
}

func (d *WiFiCSIDashboard) showHelp() {
	helpText := `Wi-Fi CSI Data Visualization Dashboard

Visualize Wi-Fi Channel State Information (CSI) data interactively.

Features:
- Grid view of CSI visualizations
- Click plots to expand
- Plot types: Amplitude, Phase, Frequency, Complex Plane
- Dark theme for analysis

CSI Data Types:
- Amplitude Heatmaps: Signal strength
- Phase Plots: Phase over time
- Frequency Response: Magnitude in frequency domain
- Complex Plane: Real vs. imaginary components`
	dialog.ShowInformation("Help - Wi-Fi CSI Visualization", helpText, d.window)
}

func (d *WiFiCSIDashboard) Run() {
	mainContainer := container.NewBorder(d.createHeader(), nil, nil, nil, d.createMainContent())
	d.window.SetContent(mainContainer)
	d.window.ShowAndRun()
}

func main() {
	dashboard := NewWiFiCSIDashboard()
	dashboard.Run()
}
