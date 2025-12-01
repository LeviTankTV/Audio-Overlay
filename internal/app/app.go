package app

import (
	"XORosho/internal/job"
	"XORosho/internal/service"
	"context"
)

type App struct {
	overlayService service.AudioOverlayService
}

func NewApp(overlayService service.AudioOverlayService) *App {
	return &App{
		overlayService: overlayService,
	}
}

func (a *App) Run(ctx context.Context, params job.AudioOverlayParams) error {
	// Валидация параметров
	if params.VideoID == "" {
		return ErrMissingVideoID
	}
	if params.AudioID == "" {
		return ErrMissingAudioID
	}
	if params.OutputID == "" {
		// Генерируем outputID если не указан
		params.OutputID = "overlay_" + params.VideoID
	}

	return a.overlayService.OverlayAudio(ctx, params)
}

// Ошибки приложения
var (
	ErrMissingVideoID = newAppError("video ID is required")
	ErrMissingAudioID = newAppError("audio ID is required")
)

type appError struct {
	message string
}

func newAppError(msg string) error {
	return &appError{message: msg}
}

func (e *appError) Error() string {
	return e.message
}
