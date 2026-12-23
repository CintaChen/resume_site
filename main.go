package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"
)

const (
	messageLimit  = 50
	nameLimit     = 30
	contentLimit  = 500
	messageBytes  = 8 * 1024
	frontendDir   = "frontend/dist"
	defaultData   = "data.json"
	serverAddress = ":8000"
)

type messageInput struct {
	Name    string `json:"name"`
	Content string `json:"content"`
}

type message struct {
	messageInput
	CreatedAt time.Time `json:"createdAt"`
}

type project struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	Link string `json:"link"`
}

var projects = []project{
	{Name: "个人作品集网站", Desc: "用交互动效呈现简历、技能和项目经历。", Link: "/"},
	{Name: "AI 对话助手 UI", Desc: "一个面向 AI 对话的界面设计示例。", Link: "https://example.com/"},
	{Name: "创意动效实验室", Desc: "用 CSS 动画探索网页微交互。", Link: "https://example.org/"},
}

type siteData struct {
	Visits   uint64    `json:"visits"`
	Messages []message `json:"messages"`
}

type store struct {
	mu   sync.Mutex
	path string
	data siteData
}

func openStore(path string) (*store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, err
	}
	storage := &store{path: path, data: siteData{Messages: []message{}}}
	contents, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return storage, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(contents, &storage.data); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	return storage, nil
}

func (storage *store) saveLocked(next siteData) error {
	file, err := os.CreateTemp(filepath.Dir(storage.path), ".resume-data-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := json.NewEncoder(file).Encode(next); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	if err := os.Rename(file.Name(), storage.path); err != nil {
		return err
	}
	storage.data = next
	return nil
}

func (storage *store) recordVisit() (uint64, error) {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	next := storage.data
	next.Visits++
	return next.Visits, storage.saveLocked(next)
}

func (storage *store) addMessage(input messageInput) error {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	next := storage.data
	next.Messages = append(next.Messages, message{messageInput: input, CreatedAt: time.Now().UTC()})
	return storage.saveLocked(next)
}

func (storage *store) recentMessages() []message {
	storage.mu.Lock()
	items := make([]message, len(storage.data.Messages))
	copy(items, storage.data.Messages)
	storage.mu.Unlock()
	slices.Reverse(items)
	slices.SortStableFunc(items, func(first, second message) int {
		return second.CreatedAt.Compare(first.CreatedAt)
	})
	return items[:min(len(items), messageLimit)]
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	writer.Header().Set("Cache-Control", "no-store")
	writer.Header().Set("X-Content-Type-Options", "nosniff")
	writer.WriteHeader(status)
	if err := json.NewEncoder(writer).Encode(value); err != nil {
		log.Printf("Write JSON response: %v", err)
	}
}

func writeError(writer http.ResponseWriter, status int, text string) {
	writeJSON(writer, status, map[string]string{"error": text})
}

func methodNotAllowed(writer http.ResponseWriter, allowed string) {
	writer.Header().Set("Allow", allowed)
	writeError(writer, http.StatusMethodNotAllowed, "请求方法不受支持")
}

func (storage *store) handleStats(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer, http.MethodGet)
		return
	}
	visits, err := storage.recordVisit()
	if err != nil {
		log.Printf("Save visit: %v", err)
		writeError(writer, http.StatusInternalServerError, "暂时无法保存访客统计")
		return
	}
	writeJSON(writer, http.StatusOK, map[string]uint64{"visits": visits})
}

func handleProjects(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		methodNotAllowed(writer, http.MethodGet)
		return
	}
	writeJSON(writer, http.StatusOK, projects)
}

func (storage *store) handleMessages(writer http.ResponseWriter, request *http.Request) {
	switch request.Method {
	case http.MethodGet:
		writeJSON(writer, http.StatusOK, storage.recentMessages())
	case http.MethodPost:
		storage.submitMessage(writer, request)
	default:
		methodNotAllowed(writer, "GET, POST")
	}
}

func (storage *store) submitMessage(writer http.ResponseWriter, request *http.Request) {
	mediaType, _, err := mime.ParseMediaType(request.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(writer, http.StatusUnsupportedMediaType, "请求需要使用 application/json")
		return
	}
	request.Body = http.MaxBytesReader(writer, request.Body, messageBytes)
	decoder := json.NewDecoder(request.Body)
	decoder.DisallowUnknownFields()
	var input messageInput
	err = decoder.Decode(&input)
	if err == nil {
		err = decoder.Decode(new(any))
		if err == io.EOF {
			err = nil
		} else if err == nil {
			err = errors.New("multiple JSON values")
		}
	}
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(writer, http.StatusRequestEntityTooLarge, "留言请求过大")
		} else {
			writeError(writer, http.StatusBadRequest, "留言 JSON 格式不正确")
		}
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	input.Content = strings.TrimSpace(input.Content)
	if input.Name == "" || input.Content == "" {
		writeError(writer, http.StatusBadRequest, "请填写名字和留言内容")
		return
	}
	if utf8.RuneCountInString(input.Name) > nameLimit || utf8.RuneCountInString(input.Content) > contentLimit {
		writeError(writer, http.StatusBadRequest, "名字最多 30 字，留言最多 500 字")
		return
	}
	if err := storage.addMessage(input); err != nil {
		log.Printf("Save message: %v", err)
		writeError(writer, http.StatusInternalServerError, "暂时无法保存留言")
		return
	}
	writeJSON(writer, http.StatusCreated, map[string]bool{"ok": true})
}

func newHandler(storage *store) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/stats", storage.handleStats)
	mux.HandleFunc("/api/messages", storage.handleMessages)
	mux.HandleFunc("/api/projects", handleProjects)
	mux.HandleFunc("/api/", func(writer http.ResponseWriter, request *http.Request) {
		writeError(writer, http.StatusNotFound, "接口不存在")
	})
	mux.HandleFunc("GET /{$}", func(writer http.ResponseWriter, request *http.Request) {
		http.ServeFile(writer, request, filepath.Join(frontendDir, "index.html"))
	})
	mux.HandleFunc("GET /main.html", func(writer http.ResponseWriter, request *http.Request) {
		http.Redirect(writer, request, "/", http.StatusMovedPermanently)
	})
	mux.Handle("GET /assets/{file}", http.FileServer(http.Dir(frontendDir)))
	return mux
}

func main() {
	dataPath := os.Getenv("RESUME_DATA_FILE")
	if dataPath == "" {
		dataPath = defaultData
	}
	storage, err := openStore(dataPath)
	if err != nil {
		log.Fatalf("Open site data: %v", err)
	}
	server := &http.Server{
		Addr:              serverAddress,
		Handler:           newHandler(storage),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
	}
	signals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("Listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-signals.Done():
		deadline, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(deadline); err != nil {
			log.Printf("Server shutdown: %v", err)
		}
	}
}
