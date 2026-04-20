package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"

	"vedio-summan/pkg/storage"
)

type DownloadService struct {
	outputPath string
}

type DownloadResult struct {
	Title       string  `json:"title"`
	Duration    float64 `json:"duration"`
	Extractor   string  `json:"extractor"`
	Thumbnail   string  `json:"thumbnail"`
	VideoPath   string  `json:"video_path"`
	OriginalURL string  `json:"original_url"`
}

func NewDownloadService(outputPath string) *DownloadService {
	os.MkdirAll(outputPath, 0755)
	return &DownloadService{outputPath: outputPath}
}

var (
	downloadServiceInstance *DownloadService
	downloadServiceOnce     sync.Once
)

func GetDownloadService() *DownloadService {
	downloadServiceOnce.Do(func() {
		downloadServiceInstance = NewDownloadService(storage.GetUploadDir())
	})
	return downloadServiceInstance
}

// Quality options: "best", "1080p", "720p", "480p", "360p", "audio"
func (s *DownloadService) Download(url string, videoID string, quality string) (*DownloadResult, error) {
	// Try to use yt-dlp if available, otherwise use direct download
	if s.isYTDLPAvailable() {
		return s.downloadWithYTDLP(url, videoID, quality)
	}
	return s.downloadDirect(url, videoID)
}

func (s *DownloadService) isYTDLPAvailable() bool {
	_, err := exec.LookPath("yt-dlp")
	return err == nil
}

// sanitizeFilename removes or replaces characters that are invalid in filenames
func sanitizeFilename(name string) string {
	// Replace common invalid filename characters
	invalid := []string{"\\", "/", ":", "*", "?", "\"", "<", ">", "|", "\x00"}
	result := name
	for _, char := range invalid {
		result = replaceAll(result, char, "_")
	}
	// Trim spaces and dots from start/end
	result = trimSpacesAndDots(result)
	// Limit length
	if len(result) > 200 {
		result = result[:200]
	}
	return result
}

func replaceAll(s, old, new string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if string(s[i]) == old {
			result += new
		} else {
			result += string(s[i])
		}
	}
	return result
}

func trimSpacesAndDots(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '.') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '.') {
		end--
	}
	return s[start:end]
}

// getYTDLPFormat returns the yt-dlp format string based on quality preference
func (s *DownloadService) getYTDLPFormat(quality string) string {
	switch quality {
	case "1080p":
		return "bestvideo[height<=1080]+bestaudio/bestvideo[height<=1080]/best"
	case "720p":
		return "bestvideo[height<=720]+bestaudio/bestvideo[height<=720]/best"
	case "480p":
		return "bestvideo[height<=480]+bestaudio/bestvideo[height<=480]/best"
	case "360p":
		return "bestvideo[height<=360]+bestaudio/bestvideo[height<=360]/best"
	case "audio":
		return "bestaudio/best"
	default: // "best" or any other value
		// Use 720p as default to avoid premium-only formats on Bilibili
		return "bestvideo[height<=720]+bestaudio/bestvideo[height<=720]/best"
	}
}

func (s *DownloadService) downloadWithYTDLP(url string, videoID string, quality string) (*DownloadResult, error) {
	outputTemplate := filepath.Join(s.outputPath, videoID, "%(title)s.%(ext)s")

	// Expand short URLs and normalize
	url = expandShortURL(url)
	url = normalizeWeiboURL(url)

	// Build format string based on quality
	formatString := s.getYTDLPFormat(quality)

	// Get cookie paths
	browserCookieFlag := "--cookies-from-browser"
	browserCookieArg := "chrome"
	var cookieFilePath string

	if isWeiboURL(url) {
		cookieFilePath = filepath.Join(storage.GetCookiesDir(), "weibo_cookies.txt")
	} else {
		cookieFilePath = filepath.Join(storage.GetCookiesDir(), "youtube_cookies.txt")
	}

	// Try browser cookies first, then fallback to cookie file
	var cmd *exec.Cmd
	var err error

	// Try 1: Browser cookies (most convenient)
	log.Printf("Starting yt-dlp download (trying browser cookies first): %s", url)
	cmd = exec.Command("yt-dlp",
		"-f", formatString,
		"--output", outputTemplate,
		"--merge-output-format", "mp4",
		"--no-check-certificate",
		"--no-warnings",
		browserCookieFlag, browserCookieArg,
		"--js-runtimes", "node",
		"--remote-components", "ejs:github",
		"-q",
		url,
	)
	err = cmd.Run()

	// Try 2: Cookie file if browser cookies failed
	if err != nil {
		log.Printf("Browser cookies failed, trying cookie file for: %s", url)
		cmd = exec.Command("yt-dlp",
			"-f", formatString,
			"--output", outputTemplate,
			"--merge-output-format", "mp4",
			"--no-check-certificate",
			"--no-warnings",
			"--cookies", cookieFilePath,
			"--js-runtimes", "node",
			"--remote-components", "ejs:github",
			"-q",
			url,
		)
		err = cmd.Run()
	}

	if err != nil {
		return nil, fmt.Errorf("yt-dlp failed: %v", err)
	}
	log.Printf("yt-dlp download completed for %s", url)

	// Find the downloaded file
	videoDir := filepath.Join(s.outputPath, videoID)
	files, err := os.ReadDir(videoDir)
	if err != nil || len(files) == 0 {
		return nil, fmt.Errorf("no file found in output directory: %s", videoDir)
	}

	var videoPath string
	var thumbnailPath string
	var title string
	for _, f := range files {
		if !f.IsDir() {
			ext := strings.ToLower(filepath.Ext(f.Name()))
			if ext == ".mp4" || ext == ".mkv" || ext == ".webm" || ext == ".avi" || ext == ".mov" {
				videoPath = filepath.Join(videoDir, f.Name())
				// Use the actual filename (without extension) as title
				title = f.Name()
			} else if ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".webp" {
				// This is a thumbnail
				thumbnailPath = filepath.Join(videoDir, f.Name())
			}
		}
	}

	if videoPath == "" {
		return nil, fmt.Errorf("video file not found after download")
	}

	// Remove file extension from title
	title = strings.TrimSuffix(title, filepath.Ext(title))

	return &DownloadResult{
		Title:       title,
		VideoPath:   videoPath,
		Thumbnail:   thumbnailPath,
		OriginalURL: url,
	}, nil
}

func (s *DownloadService) downloadDirect(url string, videoID string) (*DownloadResult, error) {
	// For direct URLs, just download the file
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Determine file extension from content type or URL
	ext := s.getExtensionFromContentType(resp.Header.Get("Content-Type"), url)
	filename := fmt.Sprintf("video_%s%s", videoID[:8], ext)
	videoPath := filepath.Join(s.outputPath, videoID, filename)

	os.MkdirAll(filepath.Join(s.outputPath, videoID), 0755)

	out, err := os.Create(videoPath)
	if err != nil {
		return nil, err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return nil, err
	}

	return &DownloadResult{
		Title:       "Downloaded Video",
		VideoPath:   videoPath,
		OriginalURL: url,
	}, nil
}

func (s *DownloadService) getExtensionFromContentType(contentType, url string) string {
	switch contentType {
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	case "video/x-matroska":
		return ".mkv"
	case "audio/mpeg":
		return ".mp3"
	case "audio/wav":
		return ".wav"
	}
	// Try to get from URL
	if idx := len(filepath.Ext(url)) - 1; idx > 0 {
		ext := filepath.Ext(url)
		if len(ext) <= 5 && len(ext) > 0 {
			return ext
		}
	}
	return ".mp4"
}

func (s *DownloadService) ExtractAudio(videoPath string) (string, error) {
	if !s.isFFmpegAvailable() {
		return "", fmt.Errorf("ffmpeg not available")
	}

	audioPath := filepath.Join(filepath.Dir(videoPath), "audio.mp3")

	log.Printf("Extracting audio from: %s", videoPath)
	log.Printf("Audio output to: %s", audioPath)

	// Use exec.Command directly - Go 1.15+ handles Unicode paths on Windows
	cmd := exec.Command("ffmpeg",
		"-i", videoPath,
		"-vn",
		"-acodec", "libmp3lame",
		"-ab", "192k",
		"-y",
		audioPath,
	)

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("ffmpeg failed: %v", err)
	}

	return audioPath, nil
}

func (s *DownloadService) isFFmpegAvailable() bool {
	_, err := exec.LookPath("ffmpeg")
	return err == nil
}

func (s *DownloadService) GetVideoInfo(url string) (map[string]interface{}, error) {
	// Expand short URLs first
	url = expandShortURL(url)

	// Normalize Weibo URL if needed
	url = normalizeWeiboURL(url)

	// Check if it's a Bilibili URL
	bvid := extractBVFromURL(url)
	if bvid != "" {
		return s.getBilibiliVideoInfo(bvid)
	}

	// Check if it's a YouTube URL
	if isYouTubeURL(url) {
		return s.getYouTubeVideoInfo(url)
	}

	// Check if it's a Weibo URL
	if isWeiboURL(url) {
		return s.getWeiboVideoInfo(url)
	}

	log.Printf("GetVideoInfo: unsupported URL: %s", url)
	return nil, fmt.Errorf("unsupported URL")
}

// Expand short URLs (t.cn, etc.)
func expandShortURL(url string) string {
	// Handle t.cn short URLs
	if strings.Contains(url, "t.cn/") {
		// Use curl to follow redirect and get final URL
		// Use NUL for Windows compatibility
		cmd := exec.Command("curl", "-sL", "-o", os.DevNull, "-w", "%{url_effective}", url)
		cmd.Env = append(cmd.Env, "LANG=en_US.UTF-8")
		out, err := cmd.Output()
		if err == nil && len(out) > 0 {
			expanded := strings.TrimSpace(string(out))
			if expanded != "" && expanded != url {
				log.Printf("Expanded short URL: %s -> %s", url, expanded)
				// If redirect to passport page, extract actual URL from query param
				if strings.Contains(expanded, "passport.weibo.com") {
					if idx := strings.Index(expanded, "url="); idx != -1 {
						urlParam := expanded[idx+4:]
						// URL decode
						urlParam = strings.ReplaceAll(urlParam, "%3A", ":")
						urlParam = strings.ReplaceAll(urlParam, "%2F", "/")
						urlParam = strings.ReplaceAll(urlParam, "%3F", "?")
						urlParam = strings.ReplaceAll(urlParam, "%3D", "=")
						urlParam = strings.ReplaceAll(urlParam, "%26", "&")
						if qIdx := strings.Index(urlParam, "&"); qIdx != -1 {
							urlParam = urlParam[:qIdx]
						}
						log.Printf("Extracted video URL from passport: %s", urlParam)
						return urlParam
					}
				}
				return expanded
			}
		} else if err != nil {
			log.Printf("expandShortURL: curl error: %v", err)
		}
	}
	return url
}

// Normalize Weibo URL to the format yt-dlp expects
func normalizeWeiboURL(url string) string {
	// Handle weibo.com/v/XXXX format -> weibo.com/tv/show/1034:XXXX
	if strings.Contains(url, "weibo.com/v/") {
		// Extract the video ID
		if idx := strings.LastIndex(url, "/"); idx != -1 {
			vid := url[idx+1:]
			// Remove query parameters if any
			if qIdx := strings.Index(vid, "?"); qIdx != -1 {
				vid = vid[:qIdx]
			}
			return fmt.Sprintf("https://weibo.com/tv/show/1034:%s", vid)
		}
	}
	return url
}

func isWeiboURL(url string) bool {
	return strings.Contains(url, "weibo.com/") && (strings.Contains(url, "/tv/show/") || strings.Contains(url, "/v/"))
}

func (s *DownloadService) getWeiboVideoInfo(url string) (map[string]interface{}, error) {
	log.Printf("GetVideoInfo: fetching Weibo video info for: %s", url)

	cookieFilePath := filepath.Join(storage.GetCookiesDir(), "weibo_cookies.txt")
	var output []byte
	var err error

	// Try cookie file first if it exists
	if _, statErr := os.Stat(cookieFilePath); statErr == nil {
		cmd := exec.Command("yt-dlp",
			"--get-title", "--get-thumbnail", "--no-download",
			"--cookies", cookieFilePath, "--no-warnings", url,
		)
		output, err = cmd.Output()
		if err == nil {
			log.Printf("GetVideoInfo: weibo cookie file succeeded")
		}
	}

	// Fallback to browser cookies
	if err != nil {
		log.Printf("GetVideoInfo: weibo cookie file failed, trying browser cookies")
		cmd := exec.Command("yt-dlp",
			"--get-title", "--get-thumbnail", "--no-download",
			"--cookies-from-browser", "chrome", "--no-warnings", url,
		)
		output, err = cmd.Output()
		if err == nil {
			log.Printf("GetVideoInfo: weibo browser cookies succeeded")
		}
	}

	// All methods failed
	if err != nil {
		log.Printf("GetVideoInfo: yt-dlp failed: %v", err)
		return nil, fmt.Errorf("cookie_required: please provide Weibo cookies")
	}

	// Convert GBK to UTF-8 (yt-dlp outputs GBK on Chinese Windows)
	gbkDecoder := simplifiedchinese.GBK.NewDecoder()
	utf8Output, err := io.ReadAll(transform.NewReader(bytes.NewReader(output), gbkDecoder))
	if err != nil {
		log.Printf("GetVideoInfo: GBK decode error, using raw output: %v", err)
		utf8Output = output
	}

	lines := bytes.Split(bytes.TrimSpace(utf8Output), []byte("\n"))
	title := "Weibo Video"
	thumbnail := ""

	for _, line := range lines {
		lineStr := strings.TrimSpace(string(line))
		if len(lineStr) == 0 {
			continue
		}
		if strings.HasPrefix(lineStr, "Title:") {
			title = strings.TrimSpace(strings.TrimPrefix(lineStr, "Title:"))
		} else if strings.HasPrefix(lineStr, "Thumbnail:") {
			thumbnail = strings.TrimSpace(strings.TrimPrefix(lineStr, "Thumbnail:"))
		} else if strings.HasPrefix(lineStr, "http") && (strings.Contains(lineStr, ".jpg") || strings.Contains(lineStr, ".png") || strings.Contains(lineStr, ".jpeg") || strings.Contains(lineStr, ".webp")) {
			thumbnail = lineStr
		} else if title == "Weibo Video" && len(lineStr) > 0 && !strings.HasPrefix(lineStr, "http") {
			title = lineStr
		}
	}

	log.Printf("GetVideoInfo: Weibo title=%s", title)

	return map[string]interface{}{
		"title":     title,
		"thumbnail": thumbnail,
		"duration":  0,
	}, nil
}

func (s *DownloadService) getBilibiliVideoInfo(bvid string) (map[string]interface{}, error) {
	log.Printf("GetVideoInfo: extracted BV: %s", bvid)

	// Use Bilibili's official API
	apiURL := fmt.Sprintf("https://api.bilibili.com/x/web-interface/view?bvid=%s", bvid)
	log.Printf("GetVideoInfo: calling API: %s", apiURL)
	resp, err := http.Get(apiURL)
	if err != nil {
		log.Printf("GetVideoInfo: HTTP request failed: %v", err)
		return nil, fmt.Errorf("bilibili API request failed: %v", err)
	}
	defer resp.Body.Close()

	var result struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Title    string `json:"title"`
			Pic      string `json:"pic"`
			Duration int    `json:"duration"`
			Owner    struct {
				Name string `json:"name"`
			} `json:"owner"`
		} `json:"data"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Printf("GetVideoInfo: decode failed: %v", err)
		return nil, fmt.Errorf("failed to decode bilibili API response: %v", err)
	}

	log.Printf("GetVideoInfo: result code=%d, title=%s", result.Code, result.Data.Title)

	if result.Code != 0 {
		return nil, fmt.Errorf("bilibili API error: %s", result.Message)
	}

	return map[string]interface{}{
		"title":     result.Data.Title,
		"thumbnail": result.Data.Pic,
		"duration":  result.Data.Duration,
		"uploader":  result.Data.Owner.Name,
	}, nil
}

func (s *DownloadService) getYouTubeVideoInfo(url string) (map[string]interface{}, error) {
	log.Printf("GetVideoInfo: fetching YouTube video info for: %s", url)

	cookieFilePath := filepath.Join(storage.GetCookiesDir(), "youtube_cookies.txt")
	videoID := extractYouTubeVideoID(url)
	thumbDir := filepath.Join(storage.GetStoragePath(), "thumbnails")
	thumbOutput := filepath.Join(thumbDir, videoID) // Will be extended with .jpg by yt-dlp

	var cmd *exec.Cmd
	var err error
	var output []byte

	// Ensure thumbnail directory exists
	os.MkdirAll(thumbDir, 0755)

	// Try cookie file first if it exists
	if _, statErr := os.Stat(cookieFilePath); statErr == nil {
		log.Printf("GetVideoInfo: using cookie file: %s", cookieFilePath)
		cmd = exec.Command("yt-dlp",
			"--get-title", "--get-thumbnail", "--get-duration",
			"--write-thumbnail", "--convert-thumbnails", "jpg",
			"--no-download", "--output", thumbOutput,
			"--cookies", cookieFilePath,
			"--js-runtimes", "node", "--remote-components", "ejs:github",
			"--no-warnings", url,
		)
		output, err = cmd.CombinedOutput()
		if err == nil {
			log.Printf("GetVideoInfo: cookie file succeeded")
		}
	}

	// Try browser cookies if cookie file failed or doesn't exist
	if err != nil {
		log.Printf("GetVideoInfo: cookie file failed/unavailable, trying browser cookies")
		cmd = exec.Command("yt-dlp",
			"--get-title", "--get-thumbnail", "--get-duration",
			"--write-thumbnail", "--convert-thumbnails", "jpg",
			"--no-download", "--output", thumbOutput,
			"--cookies-from-browser", "chrome",
			"--js-runtimes", "node", "--remote-components", "ejs:github",
			"--no-warnings", url,
		)
		output, err = cmd.CombinedOutput()
		if err == nil {
			log.Printf("GetVideoInfo: browser cookies succeeded")
		}
	}

	if err != nil {
		log.Printf("GetVideoInfo: all cookie methods failed, output: %s", string(output))
		return nil, fmt.Errorf("cookie_required: please provide YouTube cookies")
	}

	gbkDecoder := simplifiedchinese.GBK.NewDecoder()
	utf8Output, err := io.ReadAll(transform.NewReader(bytes.NewReader(output), gbkDecoder))
	if err != nil {
		log.Printf("GetVideoInfo: GBK decode error, using raw output: %v", err)
		utf8Output = output
	}

	lines := bytes.Split(bytes.TrimSpace(utf8Output), []byte("\n"))
	title := "YouTube Video"
	thumbnail := ""
	duration := 0

	for _, line := range lines {
		lineStr := strings.TrimSpace(string(line))
		if len(lineStr) == 0 {
			continue
		}
		if strings.HasPrefix(lineStr, "Title:") {
			title = strings.TrimSpace(strings.TrimPrefix(lineStr, "Title:"))
		} else if strings.HasPrefix(lineStr, "Thumbnail:") {
			thumbnail = strings.TrimSpace(strings.TrimPrefix(lineStr, "Thumbnail:"))
		} else if strings.HasPrefix(lineStr, "Duration:") {
			durStr := strings.TrimSpace(strings.TrimPrefix(lineStr, "Duration:"))
			fmt.Sscanf(durStr, "%d", &duration)
		} else if strings.HasPrefix(lineStr, "http") && (strings.Contains(lineStr, ".jpg") || strings.Contains(lineStr, ".png") || strings.Contains(lineStr, ".jpeg") || strings.Contains(lineStr, ".webp") || strings.Contains(lineStr, ".gif")) {
			thumbnail = lineStr
		} else if strings.Contains(lineStr, ":") && !strings.HasPrefix(lineStr, "http") {
			durStr := lineStr
			parts := strings.Split(durStr, ":")
			if len(parts) == 2 {
				var mins, secs int
				fmt.Sscanf(parts[0], "%d", &mins)
				fmt.Sscanf(parts[1], "%d", &secs)
				duration = mins*60 + secs
			} else if len(parts) == 3 {
				var hrs, mins, secs int
				fmt.Sscanf(parts[0], "%d", &hrs)
				fmt.Sscanf(parts[1], "%d", &mins)
				fmt.Sscanf(parts[2], "%d", &secs)
				duration = hrs*3600 + mins*60 + secs
			}
		} else if title == "YouTube Video" && len(lineStr) > 0 && !strings.HasPrefix(lineStr, "http") {
			title = lineStr
		}
	}

	log.Printf("GetVideoInfo: YouTube title=%s", title)

	// Check for thumbnail with videoID as filename
	thumbnailID := ""

	// Check if thumbnail was saved with videoID as filename
	if videoID != "" {
		thumbPath := filepath.Join(thumbDir, videoID+".jpg")
		if _, err := os.Stat(thumbPath); err == nil {
			thumbnailID = videoID
			thumbnail = ""
		}
	}

	// If not found, scan thumbnails directory for any file starting with videoID
	if thumbnailID == "" && videoID != "" {
		if files, err := os.ReadDir(thumbDir); err == nil {
			for _, f := range files {
				// Check if file starts with videoID
				if !f.IsDir() && strings.HasPrefix(f.Name(), videoID) {
					// Found thumbnail with videoID prefix
					thumbnailID = videoID
					thumbnail = ""
					break
				}
			}
		}
	}

	return map[string]interface{}{
		"title":        title,
		"thumbnail":    thumbnail,
		"thumbnail_id": thumbnailID,
		"duration":     duration,
	}, nil
}

func isYouTubeURL(url string) bool {
	return strings.Contains(url, "youtube.com") || strings.Contains(url, "youtu.be")
}

func extractYouTubeVideoID(url string) string {
	// Handle youtube.com/watch?v=...
	if strings.Contains(url, "youtube.com/watch") {
		if idx := strings.Index(url, "v="); idx != -1 {
			idStart := idx + 2
			idEnd := idStart + 11
			if idEnd <= len(url) {
				return url[idStart:idEnd]
			}
		}
	}
	// Handle youtu.be/...
	if strings.Contains(url, "youtu.be/") {
		if idx := strings.Index(url, "youtu.be/"); idx != -1 {
			idStart := idx + 9
			idEnd := idStart + 11
			if idEnd <= len(url) {
				return url[idStart:idEnd]
			}
		}
	}
	return ""
}

func (s *DownloadService) downloadYouTubeThumbnail(url string, videoID string) (string, error) {
	// Use absolute storage path
	storagePath := storage.GetStoragePath()
	thumbDir := filepath.Join(storagePath, "thumbnails")
	if err := os.MkdirAll(thumbDir, 0755); err != nil {
		log.Printf("downloadYouTubeThumbnail: failed to create dir: %v", err)
		return "", err
	}

	// Output template without extension - yt-dlp handles extension
	outputTemplate := filepath.Join(thumbDir, videoID)
	cookieFilePath := filepath.Join(storage.GetCookiesDir(), "youtube_cookies.txt")

	var cmd *exec.Cmd
	var err error

	// Try cookie file first if it exists
	if _, statErr := os.Stat(cookieFilePath); statErr == nil {
		log.Printf("downloadYouTubeThumbnail: using cookie file")
		cmd = exec.Command("yt-dlp",
			"--write-thumbnail", "--convert-thumbnails", "jpg",
			"--no-download", "--output", outputTemplate,
			"--cookies", cookieFilePath,
			"--js-runtimes", "node", "--remote-components", "ejs:github",
			"--no-warnings", url,
		)
		err = cmd.Run()
		if err == nil {
			log.Printf("downloadYouTubeThumbnail: cookie file succeeded")
		}
	}

	// Try browser cookies if cookie file failed or doesn't exist
	if err != nil {
		log.Printf("downloadYouTubeThumbnail: cookie file failed, trying browser cookies")
		cmd = exec.Command("yt-dlp",
			"--write-thumbnail", "--convert-thumbnails", "jpg",
			"--no-download", "--output", outputTemplate,
			"--cookies-from-browser", "chrome",
			"--js-runtimes", "node", "--remote-components", "ejs:github",
			"--no-warnings", url,
		)
		err = cmd.Run()
		if err == nil {
			log.Printf("downloadYouTubeThumbnail: browser cookies succeeded")
		}
	}

	if err != nil {
		log.Printf("downloadYouTubeThumbnail: all methods failed: %v", err)
		return "", err
	}

	// Check if file was created
	thumbnailPath := filepath.Join(thumbDir, videoID+".jpg")
	if _, err := os.Stat(thumbnailPath); os.IsNotExist(err) {
		log.Printf("downloadYouTubeThumbnail: file not found at %s", thumbnailPath)
		return "", fmt.Errorf("thumbnail file not found")
	}

	log.Printf("downloadYouTubeThumbnail: saved to %s", thumbnailPath)
	return thumbnailPath, nil
}

func extractBVFromURL(url string) string {
	// Try to find BV number in URL patterns like:
	// https://www.bilibili.com/video/BV1xxxxxxx/
	// https://bilibili.com/video/BV1xxxxxxx/
	if idx := strings.Index(url, "BV"); idx != -1 {
		end := idx + 12
		if end > len(url) {
			end = len(url)
		}
		bv := url[idx:end]
		// Validate BV format (starts with BV, followed by letters and numbers)
		if len(bv) >= 10 && strings.HasPrefix(bv, "BV") {
			return bv
		}
	}
	return ""
}
