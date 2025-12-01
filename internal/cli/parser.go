package cli

import (
	"XORosho/internal/job"
	"flag"
	"strconv"
)

type Args struct {
	VideoID   string
	AudioID   string
	OutputID  string
	Volume    float64
	StartTime string
	Duration  string
}

func Parse() job.AudioOverlayParams {
	var (
		videoID   = flag.String("video", "", "ID видео файла")
		audioID   = flag.String("audio", "", "ID аудио файла")
		outputID  = flag.String("output", "", "ID выходного файла")
		volume    = flag.String("volume", "1.0", "Громкость аудио (например: 0.5 - половина, 2.0 - двойная)")
		startTime = flag.String("start", "", "Начало наложения (формат: HH:MM:SS или секунды)")
		duration  = flag.String("duration", "", "Длительность наложения (формат: HH:MM:SS или секунды)")
	)

	flag.Parse()

	// Парсим громкость
	vol, err := strconv.ParseFloat(*volume, 64)
	if err != nil {
		vol = 1.0
	}

	return job.AudioOverlayParams{
		VideoID:   *videoID,
		AudioID:   *audioID,
		OutputID:  *outputID,
		Volume:    vol,
		StartTime: *startTime,
		Duration:  *duration,
	}
}
