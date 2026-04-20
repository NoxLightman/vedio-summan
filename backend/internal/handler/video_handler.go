package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"vedio-summan/config"
	"vedio-summan/internal/model"
	"vedio-summan/internal/repository"
	"vedio-summan/internal/service"
	"vedio-summan/pkg/storage"

	"github.com/gin-gonic/gin"
)

type VideoHandler struct {
	repo    *repository.VideoRepository
	jobRepo *repository.JobRepository
}

func NewVideoHandler() *VideoHandler {
	return &VideoHandler{
		repo:    repository.NewVideoRepository(),
		jobRepo: repository.NewJobRepository(),
	}
}

var allowedExtensions = map[string]bool{
	".mp4": true, ".avi": true, ".mov": true, ".mkv": true, ".webm": true, ".mp3": true, ".wav": true,
}

func (h *VideoHandler) UploadVideo(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file provided"})
		return
	}

	// Validate file extension
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if !allowedExtensions[ext] {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid file type",
			"allowed": []string{".mp4", ".avi", ".mov", ".mkv", ".webm", ".mp3", ".wav"},
		})
		return
	}

	// Get optional title
	title := c.PostForm("title")
	if title == "" {
		title = file.Filename
	}

	// Get quality preference (default: best)
	quality := c.DefaultPostForm("quality", "best")

	// Generate IDs
	videoID := storage.GenerateVideoID()
	jobID := storage.GenerateVideoID()

	// Create video directory
	videoDir, err := storage.CreateVideoDirectory(videoID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create directory"})
		return
	}

	// Save file
	filePath := filepath.Join(videoDir, "original"+ext)
	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}

	// Get file size
	fileInfo, _ := os.Stat(filePath)
	fileSize := int64(0)
	if fileInfo != nil {
		fileSize = fileInfo.Size()
	}

	// Check file size
	if fileSize > config.Settings.MaxFileSize {
		os.Remove(filePath)
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": "File too large",
			"max":   config.Settings.MaxFileSize / (1024 * 1024 * 1024),
		})
		return
	}

	// Create video record
	video := &model.Video{
		ID:         videoID,
		Title:      title,
		SourceType: "upload",
		FilePath:   filePath,
		FileSize:   fileSize,
		Quality:    quality,
		Status:     "queued",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := h.repo.Create(video); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create video record"})
		return
	}

	// Create job record
	job := &model.Job{
		ID:          jobID,
		VideoID:     videoID,
		Status:      "queued",
		Progress:    0,
		CurrentStep: "queued",
		CreatedAt:   time.Now(),
	}
	if err := h.jobRepo.Create(job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job record"})
		return
	}

	// Start processing
	service.GetProcessService().StartProcessing(videoID)

	c.JSON(http.StatusOK, gin.H{
		"video_id": videoID,
		"job_id":   jobID,
		"status":   "queued",
		"message":  "Video uploaded successfully, processing started",
	})
}

func (h *VideoHandler) SubmitURL(c *gin.Context) {
	url := c.PostForm("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
		return
	}

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
		return
	}

	title := c.PostForm("title")
	if title == "" {
		title = "Video from " + url
	}

	// Get quality preference (default: best)
	quality := c.DefaultPostForm("quality", "best")

	// Generate IDs
	videoID := storage.GenerateVideoID()
	jobID := storage.GenerateVideoID()

	// Create video record
	video := &model.Video{
		ID:         videoID,
		Title:      title,
		SourceType: "url",
		SourceURL:  url,
		Quality:    quality,
		Status:     "queued",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := h.repo.Create(video); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create video record"})
		return
	}

	// Create job record
	job := &model.Job{
		ID:          jobID,
		VideoID:     videoID,
		Status:      "queued",
		Progress:    0,
		CurrentStep: "queued",
		CreatedAt:   time.Now(),
	}
	if err := h.jobRepo.Create(job); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create job record"})
		return
	}

	// Start processing
	service.GetProcessService().StartProcessing(videoID)

	c.JSON(http.StatusOK, gin.H{
		"video_id": videoID,
		"job_id":   jobID,
		"status":   "queued",
		"message":  "URL submitted successfully, download and processing started",
	})
}

func (h *VideoHandler) ListVideos(c *gin.Context) {
	skip, _ := strconv.Atoi(c.DefaultQuery("skip", "0"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))

	if limit > 100 {
		limit = 100
	}

	videos, total, err := h.repo.GetAll(skip, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch videos"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"videos": videos,
		"total":  total,
	})
}

func (h *VideoHandler) GetVideo(c *gin.Context) {
	videoID := c.Param("video_id")

	video, err := h.repo.GetByID(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	c.JSON(http.StatusOK, video)
}

func (h *VideoHandler) DeleteVideo(c *gin.Context) {
	videoID := c.Param("video_id")

	// Check if video exists
	if _, err := h.repo.GetByID(videoID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// Delete files
	storage.DeleteVideoFiles(videoID)

	// Delete from database
	h.repo.Delete(videoID)

	c.JSON(http.StatusOK, gin.H{"message": "Video deleted successfully"})
}

func (h *VideoHandler) DownloadVideo(c *gin.Context) {
	videoID := c.Param("video_id")

	video, err := h.repo.GetByID(videoID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video not found"})
		return
	}

	// Check if file exists
	if video.FilePath == "" || video.Status != "completed" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Video file not ready"})
		return
	}

	// Check if file exists on disk
	if _, err := os.Stat(video.FilePath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Video file not found"})
		return
	}

	// Get filename from path
	filename := filepath.Base(video.FilePath)

	// Set headers for download
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Transfer-Encoding", "binary")
	c.Header("Content-Disposition", "attachment; filename="+filename)
	c.Header("Content-Type", "application/octet-stream")

	c.File(video.FilePath)
}

func (h *VideoHandler) GetVideoInfo(c *gin.Context) {
	url := c.Query("url")
	if url == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
		return
	}

	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
		return
	}

	// Use yt-dlp to get video info
	info, err := service.GetDownloadService().GetVideoInfo(url)
	if err != nil {
		// Check if it's a cookie required error
		if strings.Contains(err.Error(), "cookie_required") {
			cookieHint := "youtube_cookies.txt"
			if strings.Contains(url, "weibo.com") {
				cookieHint = "weibo_cookies.txt"
			}
			c.JSON(http.StatusUnauthorized, gin.H{
				"error":        "cookie_required",
				"message":      "No valid cookies found. Please create a cookie file.",
				"cookie_file":  cookieHint,
				"cookies_dir":  storage.GetCookiesDir(),
				"instructions": "Use browser extension 'EditThisCookie' or similar to export cookies as Netscape format, or run: yt-dlp --cookies-from-browser chrome --cookies output.txt <url>",
			})
			return
		}
		// Fallback: extract video ID from URL for display
		title := extractVideoTitleFromURL(url)
		c.JSON(http.StatusOK, gin.H{
			"title":     title,
			"thumbnail": "",
			"duration":  0,
		})
		return
	}

	c.JSON(http.StatusOK, info)
}

func (h *VideoHandler) ProxyThumbnail(c *gin.Context) {
	thumbnailURL := c.Query("url")
	if thumbnailURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "url parameter is required"})
		return
	}

	if !strings.HasPrefix(thumbnailURL, "http://") && !strings.HasPrefix(thumbnailURL, "https://") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
		return
	}

	// Fetch the thumbnail
	resp, err := http.Get(thumbnailURL)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to fetch thumbnail"})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Thumbnail fetch returned non-200 status"})
		return
	}

	// Read the image
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to read thumbnail data"})
		return
	}

	// Set content type
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "image/jpeg"
	}

	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, contentType, data)
}

func (h *VideoHandler) GetLocalThumbnail(c *gin.Context) {
	videoID := c.Param("video_id")
	if videoID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "video_id is required"})
		return
	}

	// Get storage path
	storagePath := storage.GetStoragePath()
	thumbnailPath := filepath.Join(storagePath, "thumbnails", videoID+".jpg")

	// Check if file exists
	if _, err := os.Stat(thumbnailPath); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Thumbnail not found"})
		return
	}

	// Read and serve the file
	data, err := os.ReadFile(thumbnailPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read thumbnail"})
		return
	}

	c.Header("Content-Type", "image/jpeg")
	c.Header("Cache-Control", "public, max-age=86400")
	c.Data(http.StatusOK, "image/jpeg", data)
}

func (h *VideoHandler) UploadCookie(c *gin.Context) {
	platform := c.PostForm("platform") // "youtube" or "weibo"
	if platform == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform is required (youtube or weibo)"})
		return
	}

	// Determine cookie file name
	cookieFileName := platform + "_cookies.txt"
	cookiesDir := storage.GetCookiesDir()
	if err := os.MkdirAll(cookiesDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create cookies directory"})
		return
	}

	cookiePath := filepath.Join(cookiesDir, cookieFileName)

	// Check if there's a file upload (FormFile)
	file, _, err := c.Request.FormFile("cookie")
	if err == nil && file != nil {
		defer file.Close()
		data, err := io.ReadAll(file)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to read cookie file"})
			return
		}
		if err := os.WriteFile(cookiePath, data, 0644); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save cookie file"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message":    "Cookie file uploaded successfully",
			"cookieFile": cookieFileName,
			"path":       cookiePath,
		})
		return
	}

	// Check if there's raw cookie text in "cookie_text" field
	cookieText := c.PostForm("cookie_text")
	if cookieText != "" {
		// Also accept JSON format from Cookie Editor extension
		if strings.HasPrefix(strings.TrimSpace(cookieText), "[") {
			// It's JSON - convert to Netscape format if needed
			cookieText = convertCookieJSONToNetscape(cookieText)
		}
		if err := os.WriteFile(cookiePath, []byte(cookieText), 0644); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save cookie file"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"message":    "Cookie text saved successfully",
			"cookieFile": cookieFileName,
			"path":       cookiePath,
		})
		return
	}

	c.JSON(http.StatusBadRequest, gin.H{"error": "cookie file or cookie_text is required"})
}

// Cookie management handlers

func getCookieFilePath(platform string) string {
	return storage.GetCookiesDir() + "/" + platform + "_cookies.txt"
}

type CookieInfo struct {
	Platform   string `json:"platform"`
	File       string `json:"file"`
	Path       string `json:"path"`
	Exists     bool   `json:"exists"`
	Size       int64  `json:"size,omitempty"`
	ModifiedAt string `json:"modified_at,omitempty"`
}

type ListCookiesResponse struct {
	Cookies []CookieInfo `json:"cookies"`
}

func (h *VideoHandler) ListCookies(c *gin.Context) {
	platforms := []string{"youtube", "weibo"}
	var cookies []CookieInfo

	for _, platform := range platforms {
		path := getCookieFilePath(platform)
		info := CookieInfo{
			Platform: platform,
			File:     platform + "_cookies.txt",
			Path:     path,
			Exists:   false,
		}

		if stat, err := os.Stat(path); err == nil {
			info.Exists = true
			info.Size = stat.Size()
			info.ModifiedAt = stat.ModTime().Format(time.RFC3339)
		}

		cookies = append(cookies, info)
	}

	c.JSON(http.StatusOK, ListCookiesResponse{Cookies: cookies})
}

func (h *VideoHandler) DeleteCookie(c *gin.Context) {
	platform := c.Param("platform")
	if platform != "youtube" && platform != "weibo" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform must be youtube or weibo"})
		return
	}

	path := getCookieFilePath(platform)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		c.JSON(http.StatusNotFound, gin.H{"error": "cookie file does not exist"})
		return
	}

	if err := os.Remove(path); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete cookie file"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "cookie deleted successfully"})
}

func (h *VideoHandler) ValidateCookie(c *gin.Context) {
	var req struct {
		Platform string `json:"platform" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform is required"})
		return
	}

	if req.Platform != "youtube" && req.Platform != "weibo" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform must be youtube or weibo"})
		return
	}

	path := getCookieFilePath(req.Platform)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		c.JSON(http.StatusOK, gin.H{"valid": false, "error": "cookie file does not exist"})
		return
	}

	// Test the cookie by running yt-dlp with the cookie file
	if req.Platform == "youtube" {
		// Use homepage to validate cookie - it returns JSON if cookie works
		cmd := exec.Command("yt-dlp", "--cookies", path, "--no-warnings", "--flat-playlist", "--dump-json", "https://www.youtube.com")
		output, _ := cmd.CombinedOutput()
		outputStr := string(output)
		if len(outputStr) > 10 && (strings.Contains(outputStr, `"title"`) || strings.Contains(outputStr, `"id"`)) {
			c.JSON(http.StatusOK, gin.H{"valid": true})
			return
		}
		c.JSON(http.StatusOK, gin.H{"valid": false, "error": outputStr})
		return
	}

	// For Weibo, the URL pattern must include /tv/show/ or /v/ which we can't guess
	// So we do a basic existence check: file exists + non-empty + is readable
	fileInfo, err := os.Stat(path)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"valid": false, "error": "cookie file does not exist"})
		return
	}
	if fileInfo.Size() < 10 {
		c.JSON(http.StatusOK, gin.H{"valid": false, "error": "cookie file is too small or empty"})
		return
	}
	// Basic format check - Netscape cookie files should have ".domain" pattern
	content, _ := os.ReadFile(path)
	if len(content) > 0 && bytes.Contains(content, []byte(".weibo.com")) || bytes.Contains(content, []byte(".sina.com")) {
		c.JSON(http.StatusOK, gin.H{"valid": true})
		return
	}
	c.JSON(http.StatusOK, gin.H{"valid": false, "error": "cookie file content does not look like a valid Netscape cookie for Weibo"})
}

// convertCookieJSONToNetscape converts Cookie Editor JSON export to Netscape format
// Cookie Editor exports: [{"domain":".youtube.com","name":"SID","value":"...",...],...]
// Netscape format: .youtube.com	TRUE	/	TRUE	0	SID	...
func convertCookieJSONToNetscape(jsonStr string) string {
	var cookies []map[string]interface{}
	if err := json.Unmarshal([]byte(jsonStr), &cookies); err != nil {
		return jsonStr // Return as-is if not valid JSON
	}

	var sb strings.Builder
	for _, c := range cookies {
		domain, _ := c["domain"].(string)
		name, _ := c["name"].(string)
		value, _ := c["value"].(string)
		path, _ := c["path"].(string)
		if path == "" {
			path = "/"
		}

		// Netscape format: domain	include_subdomains	path	secure	expiry	name	value
		secure := "FALSE"
		if s, ok := c["secure"].(bool); ok && s {
			secure = "TRUE"
		}

		expiry := "0"
		if e, ok := c["expirationDate"].(float64); ok {
			expiry = strconv.FormatInt(int64(e), 10)
		} else if e, ok := c["expires"].(float64); ok {
			expiry = strconv.FormatInt(int64(e), 10)
		}

		sb.WriteString(domain)
		sb.WriteString("\tTRUE\t")
		sb.WriteString(path)
		sb.WriteString("\t")
		sb.WriteString(secure)
		sb.WriteString("\t")
		sb.WriteString(expiry)
		sb.WriteString("\t")
		sb.WriteString(name)
		sb.WriteString("\t")
		sb.WriteString(value)
		sb.WriteString("\n")
	}
	return sb.String()
}

func extractVideoTitleFromURL(url string) string {
	// Try to extract video ID from various platforms
	if strings.Contains(url, "bilibili.com") {
		// Try to find BV number
		if idx := strings.Index(url, "BV"); idx != -1 {
			end := idx + 12
			if end > len(url) {
				end = len(url)
			}
			bv := url[idx:end]
			return "Bilibili Video " + bv
		}
	}
	if strings.Contains(url, "youtube.com") || strings.Contains(url, "youtu.be") {
		return "YouTube Video"
	}
	if strings.Contains(url, "douyin.com") {
		return "抖音视频"
	}
	return "Video"
}
