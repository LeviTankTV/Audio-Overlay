package overlay

import (
    "context"
    "fmt"
    "os"
    "os/exec"
    "strconv"
    "strings"
    "XORosho/internal/job"
)

// AudioOverlay накладывает аудио на видео с помощью FFmpeg
type AudioOverlay interface {
    Apply(ctx context.Context, params job.AudioOverlayParams, videoPath, audioPath, outputPath string) error
}

type FFmpegOverlay struct{}

func NewFFmpegOverlay() AudioOverlay {
    return &FFmpegOverlay{}
}

func (f *FFmpegOverlay) Apply(ctx context.Context, params job.AudioOverlayParams, videoPath, audioPath, outputPath string) error {
    args := buildFFmpegArgs(params, videoPath, audioPath, outputPath)
    
    fmt.Printf("[DEBUG] Running FFmpeg: ffmpeg %s\n", strings.Join(args, " "))
    
    cmd := exec.CommandContext(ctx, "ffmpeg", args...)
    cmd.Stderr = os.Stderr // Выводим ошибки в консоль
    
    if err := cmd.Run(); err != nil {
        return fmt.Errorf("ffmpeg failed: %w", err)
    }
    
    return nil
}

func buildFFmpegArgs(params job.AudioOverlayParams, videoPath, audioPath, outputPath string) []string {
    args := []string{}
    
    // Если указано время начала, применяем его к видео
    if params.StartTime != "" {
        args = append(args, "-ss", params.StartTime)
    }
    
    // Видео вход
    args = append(args, "-i", videoPath)
    
    // Аудио вход (без начального времени, чтобы синхронизировать)
    args = append(args, "-i", audioPath)
    
    // Основные параметры
    args = append(args,
        "-c:v", "copy", // Копируем видео
        "-c:a", "aac",  // Конвертируем аудио в AAC
        "-b:a", "192k",
    )
    
    // Фильтр для выбора дорожек
    args = append(args,
        "-map", "0:v:0", // Видео из первого файла
        "-map", "1:a:0", // Аудио из второго файла
    )
    
    // Длительность
    if params.Duration != "" {
        args = append(args, "-t", params.Duration)
    } else {
        // Если длительность не указана, используем самую короткую
        args = append(args, "-shortest")
    }
    
    args = append(args, "-y", outputPath)
    
    return args
}

func buildAudioFilter(params job.AudioOverlayParams) string {
    var filters []string
    
    // Регулировка громкости
    if params.Volume != 1.0 && params.Volume > 0 {
        filters = append(filters, fmt.Sprintf("volume=volume=%f", params.Volume))
    }
    
    if len(filters) == 0 {
        return ""
    }
    
    // [1:a] - вторая дорожка (аудио), афильтруем и называем [outa]
    return fmt.Sprintf("[1:a]%s[outa]", strings.Join(filters, ","))
}

// ValidateFormat проверяет поддержку форматов
func ValidateFormat(filename string) bool {
    supported := map[string]bool{
        ".mp4":  true,
        ".mov":  true,
        ".avi":  true,
        ".mkv":  true,
        ".mp3":  true,
        ".wav":  true,
        ".aac":  true,
        ".m4a":  true,
        ".flac": true,
    }
    
    ext := strings.ToLower(filename[strings.LastIndex(filename, "."):])
    return supported[ext]
}

// GetMediaDuration получает длительность медиафайла через FFprobe
func GetMediaDuration(ctx context.Context, filePath string) (float64, error) {
    cmd := exec.CommandContext(ctx, "ffprobe", 
        "-v", "error",
        "-show_entries", "format=duration",
        "-of", "default=noprint_wrappers=1:nokey=1",
        filePath,
    )
    
    output, err := cmd.Output()
    if err != nil {
        return 0, fmt.Errorf("ffprobe failed: %w", err)
    }
    
    duration, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
    if err != nil {
        return 0, fmt.Errorf("failed to parse duration: %w", err)
    }
    
    return duration, nil
}