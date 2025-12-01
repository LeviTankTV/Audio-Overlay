package job

type AudioOverlayParams struct {
	VideoID   string
	AudioID   string
	OutputID  string
	Volume    float64 // Громкость аудио (1.0 = 100%)
	StartTime string  // Начало наложения (формат HH:MM:SS или секунды)
	Duration  string  // Длительность наложения
}
