package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"text/template"
)

// Константы для размеров блоков графа
const (
	BlockWidth    = 100 // Ширина блока
	BlockHeight   = 28  // Высота блока
	BlockPaddingX = 50  // Половина ширины блока (для центрирования)
	BlockPaddingY = 14  // Половина высоты блока (для центрирования)
	ArrowOffset   = 2   // Отступ стрелки от блока
	BlockSpacingX = 130 // Горизонтальное расстояние между блоками
	BlockSpacingY = 60  // Вертикальное расстояние между группами
)

// Константы для SVG
const (
	SVGViewBoxWidth  = 600 // Ширина viewBox SVG
	SVGViewBoxHeight = 300 // Высота viewBox SVG
	ArrowMarkerSize  = 6   // Размер маркера стрелки
	ArrowMarkerRefX  = 5   // Смещение маркера по X
	ArrowMarkerRefY  = 3   // Смещение маркера по Y
)

// Константы для значений по умолчанию
const (
	DefaultVersionID    = "v1"
	DefaultFirstGroupID = "group1"
)

func main() {
	// Статические файлы
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Главная страница
	http.HandleFunc("/", indexHandler)

	// API endpoints
	http.HandleFunc("/api/versions", versionsHandler)
	http.HandleFunc("/api/graph", graphHandler)
	http.HandleFunc("/api/graph/html", graphHTMLHandler)
	http.HandleFunc("/api/context", contextHandler)
	http.HandleFunc("/api/log", logHandler) // Added stub log handler

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func indexHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, nil); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// logHandler is a stub HTTP handler serving dummy log content for the log tab
func logHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	logLines := []string{
		"2024-01-01 10:00:00 [INFO] Pipeline started.",
		"2024-01-01 10:00:05 [DEBUG] Fetching data from source.",
		"2024-01-01 10:00:10 [WARN] Slow response detected.",
		"2024-01-01 10:00:15 [INFO] Data transformation complete.",
		"2024-01-01 10:00:20 [ERROR] Failed to connect to service.",
		"2024-01-01 10:00:25 [INFO] Retrying connection.",
		"2024-01-01 10:00:30 [INFO] Pipeline finished successfully.",
	}
	for _, line := range logLines {
		w.Write([]byte(line + "\n"))
	}
}

func versionsHandler(w http.ResponseWriter, r *http.Request) {
	versions := []Version{
		{ID: "v1", Name: "Версия 1", Timestamp: "2024-01-01 10:00:00"},
		{ID: "v2", Name: "Версия 2", Timestamp: "2024-01-01 10:05:00"},
		{ID: "v3", Name: "Версия 3", Timestamp: "2024-01-01 10:10:00"},
		{ID: "v4", Name: "Версия 4", Timestamp: "2024-01-01 10:15:00"},
		{ID: "v5", Name: "Версия 5", Timestamp: "2024-01-01 10:20:00"},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(versions)
}

// getVersionID получает versionID из запроса или возвращает значение по умолчанию
func getVersionID(r *http.Request) string {
	versionID := r.URL.Query().Get("version")
	if versionID == "" {
		return DefaultVersionID
	}
	return versionID
}

func graphHandler(w http.ResponseWriter, r *http.Request) {
	versionID := getVersionID(r)
	graph := getGraphData(versionID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(graph)
}

func graphHTMLHandler(w http.ResponseWriter, r *http.Request) {
	versionID := getVersionID(r)
	graph := getGraphData(versionID)

	// Рендерим SVG граф
	w.Header().Set("Content-Type", "text/html")
	renderGraphSVG(w, graph, versionID)
}

func contextHandler(w http.ResponseWriter, r *http.Request) {
	versionID := r.URL.Query().Get("version")
	groupID := r.URL.Query().Get("group")

	// Фиктивные данные контекста - простой вектор пар string-string
	// Все ключи начинаются с префикса "context"
	context := Context{
		VersionID: versionID,
		GroupID:   groupID,
		Data: []KeyValue{
			{Key: "context.status", Value: "processed"},
			{Key: "context.timestamp", Value: "2024-01-01 10:00:00"},
			{Key: "context.pipeline_id", Value: "pipeline-123"},
			{Key: "context.metadata.source", Value: "api"},
			{Key: "context.metadata.user_id", Value: "user-456"},
			{Key: "context.metadata.session", Value: "session-789"},
			{Key: "context.metadata.processed", Value: "true"},
			{Key: "context.steps.0.name", Value: "validation", PrevValue: "aaa"},
			{Key: "context.steps.0.status", Value: "success"},
			{Key: "context.steps.0.duration", Value: "50ms"},
			{Key: "context.steps.1.name", Value: "transformation", PrevValue: "CCC"},
			{Key: "context.steps.1.status", Value: "success"},
			{Key: "context.steps.1.duration", Value: "120ms"},
			{Key: "context.very-very-very-very-very-long-string", Value: "120ms", PrevValue: "256"},
			{Key: "context.very-very-very-very-very-long-string", Value: "aaa\nbbb\nccc"},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(context)
}

func getGraphData(versionID string) Graph {
	return Graph{
		VersionID:    versionID,
		FirstGroupID: DefaultFirstGroupID,
		Groups: []Group{
			{
				ID: "group1",
				Blocks: []Block{
					{ID: "b1", Label: "Сервис 1", X: 50, Y: 40},
					{ID: "b2", Label: "Обработка 1", X: 180, Y: 40},
					{ID: "b3", Label: "Обработка 2", X: 310, Y: 40},
					{ID: "b4", Label: "Обработка 2", X: 440, Y: 40},
				},
			},
			{
				ID: "group2",
				Blocks: []Block{
					{ID: "b5", Label: "Сервис 2", X: 50, Y: 100},
					{ID: "b6", Label: "Обработка 1", X: 180, Y: 100},
				},
			},
			{
				ID: "group3",
				Blocks: []Block{
					{ID: "b7", Label: "Сервис 3", X: 50, Y: 160},
					{ID: "b8", Label: "Обработка 1", X: 180, Y: 160},
					{ID: "b9", Label: "Обработка 2", X: 310, Y: 160},
				},
			},
			{
				ID: "group4",
				Blocks: []Block{
					{ID: "b10", Label: "Сервис 4", X: 50, Y: 220},
					{ID: "b11", Label: "Обработка 1", X: 180, Y: 220},
				},
			},
		},
	}
}

func renderGraphSVG(w http.ResponseWriter, graph Graph, versionID string) {
	// Начало SVG
	w.Write([]byte(`<svg class="graph-svg" viewBox="0 0 800 800" preserveAspectRatio="xMidYMid meet" xmlns="http://www.w3.org/2000/svg">`))

	// Определения для стрелок
	w.Write([]byte(`
		<defs>
			<marker id="arrowhead" markerWidth="6" markerHeight="6" refX="5" refY="3" orient="auto" markerUnits="strokeWidth">
				<path d="M 0 0 L 6 3 L 0 6 Z" fill="currentColor" stroke="none" />
			</marker>
		</defs>
	`))

	// Рендерим вертикальные стрелки между сервисами (первыми блоками групп) - один общий контейнер
	w.Write([]byte(`<g class="vertical-arrows">`))
	for i := 0; i < len(graph.Groups)-1; i++ {
		currentGroup := graph.Groups[i]
		nextGroup := graph.Groups[i+1]

		if len(currentGroup.Blocks) > 0 && len(nextGroup.Blocks) > 0 {
			currentService := currentGroup.Blocks[0] // Первый блок (сервис)
			nextService := nextGroup.Blocks[0]       // Первый блок следующей группы

			// Вертикальная стрелка вниз между сервисами
			// Стрелка заканчивается за 2px до блока для визуального отступа
			w.Write([]byte(`<line class="arrow-line" x1="` + strconv.Itoa(currentService.X) + `" y1="` + strconv.Itoa(currentService.Y+15) + `" x2="` + strconv.Itoa(nextService.X) + `" y2="` + strconv.Itoa(nextService.Y-16) + `" />`))
		}
	}
	w.Write([]byte(`</g>`))

	// Рендерим каждую группу (каждая группа - это одна строка)
	for _, group := range graph.Groups {
		w.Write([]byte(`<g class="group-container" data-group-id="` + group.ID + `" onclick="selectGroup('` + versionID + `', '` + group.ID + `')">`))

		// Сначала рендерим стрелки вправо (кроме последнего блока)
		for i, block := range group.Blocks {
			if i < len(group.Blocks)-1 {
				nextBlock := group.Blocks[i+1]
				// Стрелка заканчивается за 2px до блока для визуального отступа
				w.Write([]byte(`<line class="arrow-line" x1="` + strconv.Itoa(block.X+50) + `" y1="` + strconv.Itoa(block.Y) + `" x2="` + strconv.Itoa(nextBlock.X-52) + `" y2="` + strconv.Itoa(nextBlock.Y) + `" />`))
			}
		}

		// Затем рендерим блоки слева направо
		for _, block := range group.Blocks {
			// Блок
			w.Write([]byte(`<rect class="block-rect" x="` + strconv.Itoa(block.X-50) + `" y="` + strconv.Itoa(block.Y-14) + `" width="100" height="28" />`))
			w.Write([]byte(`<text class="block-text" x="` + strconv.Itoa(block.X) + `" y="` + strconv.Itoa(block.Y) + `">` + block.Label + `</text>`))
		}

		w.Write([]byte(`</g>`))
	}

	// Затем закрываем SVG
	w.Write([]byte(`</svg>`))
}

// Модели данных
type Version struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Timestamp string `json:"timestamp"`
}

type Block struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
}

type Group struct {
	ID     string  `json:"id"`
	Blocks []Block `json:"blocks"`
}

type Graph struct {
	VersionID    string  `json:"version_id"`
	FirstGroupID string  `json:"first_group_id"`
	Groups       []Group `json:"groups"`
}

type KeyValue struct {
	Key       string `json:"key"`
	Value     string `json:"value"`
	PrevValue string `json:"prev_value"`
}

type Context struct {
	VersionID string     `json:"version_id"`
	GroupID   string     `json:"group_id"`
	Data      []KeyValue `json:"data"`
}
