package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

const maxUploadSize = 10 << 20 // 10 МБ

type Handler struct {
	logger *log.Logger
}

func New(logger *log.Logger) *Handler {
	return &Handler{
		logger: logger,
	}
}

func (h *Handler) Index(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)

		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	http.ServeFile(w, r, "index.html")
}

func (h *Handler) Upload(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)

		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)
		return
	}

	r.Body = http.MaxBytesReader(
		w,
		r.Body,
		maxUploadSize,
	)

	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		h.internalError(
			w,
			fmt.Errorf("parse multipart form: %w", err),
		)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		h.internalError(
			w,
			fmt.Errorf("get uploaded file: %w", err),
		)
		return
	}

	defer func() {
		if err := file.Close(); err != nil {
			h.logger.Printf(
				"close uploaded file: %v",
				err,
			)
		}
	}()

	data, err := io.ReadAll(file)
	if err != nil {
		h.internalError(
			w,
			fmt.Errorf("read uploaded file: %w", err),
		)
		return
	}

	result, err := service.Convert(string(data))
	if err != nil {
		h.internalError(
			w,
			fmt.Errorf("convert data: %w", err),
		)
		return
	}

	outputName := makeOutputName(header.Filename)

	outputFile, err := os.Create(outputName)
	if err != nil {
		h.internalError(
			w,
			fmt.Errorf("create output file: %w", err),
		)
		return
	}

	if _, err = outputFile.WriteString(result); err != nil {
		_ = outputFile.Close()

		h.internalError(
			w,
			fmt.Errorf("write output file: %w", err),
		)
		return
	}

	if err = outputFile.Close(); err != nil {
		h.internalError(
			w,
			fmt.Errorf("close output file: %w", err),
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"text/plain; charset=utf-8",
	)

	w.WriteHeader(http.StatusOK)

	if _, err = io.WriteString(w, result); err != nil {
		h.logger.Printf(
			"write response: %v",
			err,
		)
	}
}

func makeOutputName(originalName string) string {
	ext := filepath.Ext(originalName)

	timestamp := time.Now().
		UTC().
		Format("2006-01-02T15-04-05.000000000Z")

	base := strings.TrimSuffix(
		filepath.Base(originalName),
		ext,
	)

	if base == "" || base == "." {
		base = "result"
	}

	return base +
		"_converted_" +
		timestamp +
		ext
}

func (h *Handler) internalError(
	w http.ResponseWriter,
	err error,
) {
	h.logger.Printf(
		"internal server error: %v",
		err,
	)

	http.Error(
		w,
		http.StatusText(
			http.StatusInternalServerError,
		),
		http.StatusInternalServerError,
	)
}
