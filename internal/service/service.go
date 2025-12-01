package service

import (
	"XORosho/internal/job"
	"XORosho/internal/overlay"
	"XORosho/internal/storage"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// AudioOverlayService сервис для наложения аудио
type AudioOverlayService interface {
	OverlayAudio(ctx context.Context, params job.AudioOverlayParams) error
}

type OverlayService struct {
	storage storage.Storage
	overlay overlay.AudioOverlay
}

func NewOverlayService(storage storage.Storage, overlay overlay.AudioOverlay) AudioOverlayService {
	return &OverlayService{
		storage: storage,
		overlay: overlay,
	}
}

func (s *OverlayService) OverlayAudio(ctx context.Context, params job.AudioOverlayParams) error {
	// 1. Скачиваем видео во временный файл
	videoFile, err := s.downloadToTemp(ctx, params.VideoID, "video-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to download video: %w", err)
	}
	defer os.Remove(videoFile)

	// 2. Скачиваем аудио во временный файл
	audioFile, err := s.downloadToTemp(ctx, params.AudioID, "audio-*.tmp")
	if err != nil {
		return fmt.Errorf("failed to download audio: %w", err)
	}
	defer os.Remove(audioFile)

	// 3. Создаем временный выходной файл
	outputExt := filepath.Ext(params.VideoID) // Сохраняем в формате видео
	if outputExt == "" {
		outputExt = ".mp4"
	}
	outputFile, err := os.CreateTemp("", "output-*"+outputExt)
	if err != nil {
		return fmt.Errorf("failed to create temp output: %w", err)
	}
	outputPath := outputFile.Name()
	outputFile.Close()
	defer os.Remove(outputPath)

	// 4. Применяем наложение аудио
	if err := s.overlay.Apply(ctx, params, videoFile, audioFile, outputPath); err != nil {
		return fmt.Errorf("overlay failed: %w", err)
	}

	// 5. Загружаем результат
	if err := s.uploadFromTemp(ctx, params.OutputID, outputPath); err != nil {
		return fmt.Errorf("failed to upload result: %w", err)
	}

	return nil
}

func (s *OverlayService) downloadToTemp(ctx context.Context, fileID, pattern string) (string, error) {
	// Создаем временный файл
	tmpFile, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", err
	}
	defer tmpFile.Close()

	// Получаем файл из хранилища
	reader, err := s.storage.Get(ctx, fileID)
	if err != nil {
		os.Remove(tmpFile.Name())
		return "", err
	}
	defer reader.Close()

	// Копируем данные
	if _, err := io.Copy(tmpFile, reader); err != nil {
		os.Remove(tmpFile.Name())
		return "", err
	}

	// Сбрасываем позицию чтения
	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		os.Remove(tmpFile.Name())
		return "", err
	}

	return tmpFile.Name(), nil
}

func (s *OverlayService) uploadFromTemp(ctx context.Context, fileID, tempPath string) error {
	// Открываем временный файл
	file, err := os.Open(tempPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Создаем writer в хранилище
	writer, err := s.storage.Put(ctx, fileID)
	if err != nil {
		return err
	}
	defer writer.Close()

	// Копируем данные
	_, err = io.Copy(writer, file)
	return err
}
