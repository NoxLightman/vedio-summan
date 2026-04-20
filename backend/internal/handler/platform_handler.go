package handler

import (
	"net/http"
	"os"
	"strings"

	"vedio-summan/internal/model"
	"vedio-summan/pkg/database"
	"vedio-summan/pkg/storage"

	"github.com/gin-gonic/gin"
)

type PlatformHandler struct{}

func NewPlatformHandler() *PlatformHandler {
	return &PlatformHandler{}
}

// Default platforms to seed
var defaultPlatforms = []model.Platform{
	// International
	{Name: "youtube", DisplayName: "YouTube", URLPatterns: "youtube.com,youtu.be", IconName: "Youtube", Region: "international", Priority: 100},
	{Name: "twitter", DisplayName: "Twitter / X", URLPatterns: "twitter.com,x.com", IconName: "Twitter", Region: "international", Priority: 90},
	{Name: "pornhub", DisplayName: "Pornhub", URLPatterns: "pornhub.com", IconName: "Eye", Region: "international", Priority: 80},
	{Name: "tiktok", DisplayName: "TikTok", URLPatterns: "tiktok.com", IconName: "Music", Region: "international", Priority: 85},
	{Name: "instagram", DisplayName: "Instagram", URLPatterns: "instagram.com", IconName: "Instagram", Region: "international", Priority: 75},
	{Name: "facebook", DisplayName: "Facebook", URLPatterns: "facebook.com,fb.watch", IconName: "Facebook", Region: "international", Priority: 70},
	{Name: "reddit", DisplayName: "Reddit", URLPatterns: "reddit.com,old.reddit.com", IconName: "MessageSquare", Region: "international", Priority: 60},
	{Name: "twitch", DisplayName: "Twitch", URLPatterns: "twitch.tv", IconName: "Tv", Region: "international", Priority: 55},
	{Name: "vimeo", DisplayName: "Vimeo", URLPatterns: "vimeo.com", IconName: "Video", Region: "international", Priority: 50},

	// Domestic
	{Name: "weibo", DisplayName: "微博 Weibo", URLPatterns: "weibo.com,t.cn", IconName: "Globe", Region: "domestic", Priority: 100},
	{Name: "bilibili", DisplayName: "Bilibili", URLPatterns: "bilibili.com,b23.tv", IconName: "Play", Region: "domestic", Priority: 95},
	{Name: "douyin", DisplayName: "抖音 Douyin", URLPatterns: "douyin.com", IconName: "Music2", Region: "domestic", Priority: 90},
	{Name: "kuaishou", DisplayName: "快手 Kuaishou", URLPatterns: "kuaishou.com", IconName: "Camera", Region: "domestic", Priority: 80},
	{Name: "xiaohongshu", DisplayName: "小红书 RedNote", URLPatterns: "xiaohongshu.com", IconName: "BookOpen", Region: "domestic", Priority: 75},
	{Name: "zhihu", DisplayName: "知乎", URLPatterns: "zhihu.com", IconName: "HelpCircle", Region: "domestic", Priority: 65},
	{Name: "douyu", DisplayName: "斗鱼 Douyu", URLPatterns: "douyu.com", IconName: "Radio", Region: "domestic", Priority: 60},
	{Name: "huya", DisplayName: "虎牙 Huya", URLPatterns: "huya.com", IconName: "Mic", Region: "domestic", Priority: 55},
	{Name: "iqiyi", DisplayName: "爱奇艺 IQIYI", URLPatterns: "iqiyi.com", IconName: "Film", Region: "domestic", Priority: 50},
	{Name: "tencent_video", DisplayName: "腾讯视频", URLPatterns: "v.qq.com", IconName: "Tv2", Region: "domestic", Priority: 45},
	{Name: "youku", DisplayName: "优酷 Youku", URLPatterns: "youku.com", IconName: "PlaySquare", Region: "domestic", Priority: 40},
}

func (h *PlatformHandler) SeedPlatforms() {
	db := database.GetDB()

	for _, p := range defaultPlatforms {
		var existing model.Platform
		if db.Where("name = ?", p.Name).First(&existing).Error != nil {
			// Already exists, skip
			continue
		}
		p.CookiePath = storage.GetCookiesDir() + "/" + p.Name + "_cookies.txt"
		db.Create(&p)
	}
}

func (h *PlatformHandler) ListPlatforms(c *gin.Context) {
	db := database.GetDB()
	var platforms []model.Platform

	region := c.Query("region") // "international" or "domestic"
	query := db.Order("region ASC, priority DESC")

	if region != "" {
		query = query.Where("region = ?", region)
	}

	query.Find(&platforms)

	// Compute cookie existence for each
	for i := range platforms {
		if stat, err := os.Stat(platforms[i].CookiePath); err == nil {
			platforms[i].CookieExists = true
			platforms[i].CookieSize = stat.Size()
		}
	}

	c.JSON(http.StatusOK, gin.H{"platforms": platforms})
}

func (h *PlatformHandler) GetPlatform(c *gin.Context) {
	name := c.Param("name")
	db := database.GetDB()
	var platform model.Platform

	if err := db.Where("name = ?", name).First(&platform).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
		return
	}

	if stat, err := os.Stat(platform.CookiePath); err == nil {
		platform.CookieExists = true
		platform.CookieSize = stat.Size()
	}

	c.JSON(http.StatusOK, platform)
}

func (h *PlatformHandler) CreatePlatform(c *gin.Context) {
	var platform model.Platform
	if err := c.ShouldBindJSON(&platform); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate name (alphanumeric + underscore only)
	if strings.ContainsAny(platform.Name, " !@#$%^&*()-=+[]{}|;:',.<>?/\\~`") {
		c.JSON(http.StatusBadRequest, gin.H{"error": "platform name can only contain letters, numbers, and underscores"})
		return
	}

	// Set cookie path
	platform.CookiePath = storage.GetCookiesDir() + "/" + platform.Name + "_cookies.txt"

	db := database.GetDB()
	if db.Where("name = ?", platform.Name).First(&model.Platform{}).Error == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "platform already exists"})
		return
	}

	db.Create(&platform)
	c.JSON(http.StatusCreated, platform)
}

func (h *PlatformHandler) UpdatePlatform(c *gin.Context) {
	name := c.Param("name")
	db := database.GetDB()
	var platform model.Platform

	if err := db.Where("name = ?", name).First(&platform).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Don't allow changing name
	delete(updates, "name")
	delete(updates, "cookie_path") // cookie_path is auto-generated

	db.Model(&platform).Updates(updates)
	c.JSON(http.StatusOK, platform)
}

func (h *PlatformHandler) DeletePlatform(c *gin.Context) {
	name := c.Param("name")
	db := database.GetDB()
	var platform model.Platform

	if err := db.Where("name = ?", name).First(&platform).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "platform not found"})
		return
	}

	// Delete cookie file if exists
	if _, err := os.Stat(platform.CookiePath); err == nil {
		os.Remove(platform.CookiePath)
	}

	db.Delete(&platform)
	c.JSON(http.StatusOK, gin.H{"message": "platform deleted"})
}

// MatchPlatform finds the best matching platform for a given URL
func MatchPlatform(url string) *model.Platform {
	db := database.GetDB()
	var platforms []model.Platform

	// Order by priority DESC to check most likely platforms first
	db.Where("enabled = ?", true).Order("priority DESC").Find(&platforms)

	for _, p := range platforms {
		patterns := strings.Split(p.URLPatterns, ",")
		for _, pattern := range patterns {
			pattern = strings.TrimSpace(pattern)
			if pattern != "" && strings.Contains(strings.ToLower(url), strings.ToLower(pattern)) {
				return &p
			}
		}
	}
	return nil
}

// GetCookiePath returns the cookie path for a given platform name
func GetCookiePath(platformName string) string {
	return storage.GetCookiesDir() + "/" + platformName + "_cookies.txt"
}
