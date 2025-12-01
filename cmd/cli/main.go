package main

import (
	"XORosho/internal/app"
	"XORosho/internal/cli"
	"XORosho/internal/overlay"
	"XORosho/internal/service"
	"XORosho/internal/storage/local"
	"context"
	"flag"
	"log"
	"os"
	"time"
)

func main() {
	// Парсим аргументы
	params := cli.Parse()

	// Проверяем обязательные аргументы
	if params.VideoID == "" || params.AudioID == "" {
		log.Println("Использование:")
		flag.PrintDefaults()
		log.Fatal("Требуются --video и --audio")
	}

	// Контекст с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	log.Printf("🚀 Наложение аудио: видео=%s, аудио=%s, выход=%s",
		params.VideoID, params.AudioID, params.OutputID)

	// Инициализация зависимостей
	storage := local.NewLocalStorage("./media")
	ffmpegOverlay := overlay.NewFFmpegOverlay()
	overlayService := service.NewOverlayService(storage, ffmpegOverlay)
	application := app.NewApp(overlayService)

	// Запуск
	if err := application.Run(ctx, params); err != nil {
		log.Fatalf("❌ Ошибка наложения аудио: %v", err)
		os.Exit(1)
	}

	log.Printf("✅ Готово! Результат: %s", params.OutputID)
}
