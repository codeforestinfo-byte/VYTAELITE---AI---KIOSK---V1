package routers

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"vyta-backend/auth"
	"vyta-backend/models"
	"vyta-backend/r2"
	"vyta-backend/supabase"
)

type AdvertisementsRouter struct {
	DB *pgxpool.Pool
}

var (
	STORAGE_BUCKET   = "advertisements"
	VIDEO_EXTENSIONS = []string{".mp4", ".webm", ".mov", ".avi", ".mkv", ".m4v"}
)

func NewAdvertisementsRouter(db *pgxpool.Pool) *AdvertisementsRouter {
	return &AdvertisementsRouter{DB: db}
}

func buildAssetURL(fileID string) string {
	r2c := r2.GetClient()
	if r2c != nil {
		return r2c.GetPublicURL(fileID)
	}
	supabaseURL := os.Getenv("SUPABASE_URL")
	if supabaseURL == "" {
		supabaseURL = "https://rsswpklnuehwshmrrikr.supabase.co"
	}
	return fmt.Sprintf("%s/storage/v1/object/public/%s/%s", supabaseURL, STORAGE_BUCKET, fileID)
}

func buildDirectusAssetURL(fileID string) string {
	directusURL := os.Getenv("DIRECTUS_URL")
	if directusURL == "" {
		directusURL = "http://localhost:8055"
	}
	return fmt.Sprintf("%s/assets/%s", directusURL, fileID)
}

func isVideoFile(filename string) bool {
	lower := strings.ToLower(filename)
	for _, ext := range VIDEO_EXTENSIONS {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func isVideoURL(url string) bool {
	lower := strings.ToLower(url)
	for _, ext := range VIDEO_EXTENSIONS {
		if strings.Contains(lower, ext) {
			return true
		}
	}
	return false
}

func uploadFile(file io.Reader, filename, folder, contentType string) (string, error) {
	ext := filepath.Ext(filename)
	uniqueName := uuid.New().String()
	key := fmt.Sprintf("%s/%s%s", folder, uniqueName, ext)

	content, err := io.ReadAll(file)
	if err != nil {
		return "", err
	}

	r2c := r2.GetClient()
	if r2c != nil {
		err = r2c.Upload(key, content, contentType)
		if err != nil {
			return "", err
		}
		return key, nil
	}

	sb := supabase.NewAdminClient()
	sb.CreateBucketIfNotExists(STORAGE_BUCKET)
	err = sb.UploadFile(STORAGE_BUCKET, key, content, contentType)
	if err != nil {
		return "", err
	}

	return key, nil
}

func deleteFile(fileID string) {
	if fileID == "" {
		return
	}
	r2c := r2.GetClient()
	if r2c != nil {
		_ = r2c.Delete(fileID)
		return
	}
	sb := supabase.NewAdminClient()
	_ = sb.DeleteFile(STORAGE_BUCKET, fileID)
}

const adSelectCols = "id, title, media_type, image_id, video_id, duration_seconds, is_active, start_date, end_date, priority, created_at, updated_at, show_immediately"

type adScanRow struct {
	ID              string
	Title           string
	MediaType       string
	ImageID         *string
	VideoID         *string
	DurationSeconds int32
	IsActive        *bool
	StartDate       *time.Time
	EndDate         *time.Time
	Priority        *int32
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
	ShowImmediately *bool
}

func (r *adScanRow) toResponse() models.AdvertisementResponse {
	resp := models.AdvertisementResponse{
		ID:              r.ID,
		Title:           r.Title,
		MediaType:       r.MediaType,
		DurationSeconds: int(r.DurationSeconds),
		Priority:        0,
		IsActive:        false,
		ShowImmediately: true,
	}

	if r.IsActive != nil {
		resp.IsActive = *r.IsActive
	}
	if r.ShowImmediately != nil {
		resp.ShowImmediately = *r.ShowImmediately
	}
	if r.Priority != nil {
		resp.Priority = int(*r.Priority)
	}

	backendURL := os.Getenv("BACKEND_URL")
	if backendURL == "" {
		backendURL = "https://vyta-backend.fly.dev"
	}

	if r.ImageID != nil {
		imgID := *r.ImageID
		resp.ImageID = &imgID
		if strings.Contains(imgID, "/") {
			resp.ImageURL = strPtr(buildAssetURL(imgID))
		} else {
			resp.ImageURL = strPtr(fmt.Sprintf("%s/api/v1/media/%s", backendURL, imgID))
		}
	}
	if r.VideoID != nil {
		vidID := *r.VideoID
		resp.VideoID = &vidID
		if strings.Contains(vidID, "/") {
			resp.VideoURL = strPtr(buildAssetURL(vidID))
		} else {
			resp.VideoURL = strPtr(fmt.Sprintf("%s/api/v1/media/%s", backendURL, vidID))
		}
	}

	if resp.ImageURL != nil && isVideoURL(*resp.ImageURL) {
		resp.MediaType = "video"
		resp.VideoURL = resp.ImageURL
		resp.VideoID = resp.ImageID
		resp.ImageURL = nil
		resp.ImageID = nil
	}

	if r.StartDate != nil {
		s := r.StartDate.Format(time.RFC3339)
		resp.StartDate = &s
	}
	if r.EndDate != nil {
		s := r.EndDate.Format(time.RFC3339)
		resp.EndDate = &s
	}
	if r.CreatedAt != nil {
		s := r.CreatedAt.Format(time.RFC3339)
		resp.CreatedAt = &s
	}
	if r.UpdatedAt != nil {
		s := r.UpdatedAt.Format(time.RFC3339)
		resp.UpdatedAt = &s
	}

	return resp
}

func scanAdRow(rows pgx.Rows) (*models.AdvertisementResponse, error) {
	var row adScanRow
	err := rows.Scan(&row.ID, &row.Title, &row.MediaType, &row.ImageID, &row.VideoID,
		&row.DurationSeconds, &row.IsActive, &row.StartDate, &row.EndDate,
		&row.Priority, &row.CreatedAt, &row.UpdatedAt, &row.ShowImmediately)
	if err != nil {
		return nil, err
	}
	resp := row.toResponse()
	return &resp, nil
}

func (r *AdvertisementsRouter) GetActiveAdvertisements(c *gin.Context) {
	ctx := context.Background()

	rows, err := r.DB.Query(ctx, `
		SELECT `+adSelectCols+` FROM advertisements
		WHERE is_active = TRUE
		  AND (
		    show_immediately = TRUE
		    OR (
		      (start_date IS NULL OR start_date <= NOW())
		      AND (end_date IS NULL OR end_date >= NOW())
		    )
		  )
		ORDER BY priority DESC, created_at DESC`)
	if err != nil {
		log.Printf("GetActiveAdvertisements query error: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch advertisements"})
		return
	}
	defer rows.Close()

	var results []models.AdvertisementResponse
	for rows.Next() {
		resp, err := scanAdRow(rows)
		if err != nil {
			log.Printf("GetActiveAdvertisements scan error: %v", err)
			continue
		}
		results = append(results, *resp)
	}

	if results == nil {
		results = []models.AdvertisementResponse{}
	}

	c.JSON(http.StatusOK, results)
}

func (r *AdvertisementsRouter) ListAdvertisements(c *gin.Context) {
	ctx := context.Background()
	activeOnly := c.Query("active_only") == "true"

	var query string
	if activeOnly {
		query = `SELECT ` + adSelectCols + ` FROM advertisements
		         WHERE is_active = TRUE
		           AND (
		             show_immediately = TRUE
		             OR (
		               (start_date IS NULL OR start_date <= NOW())
		               AND (end_date IS NULL OR end_date >= NOW())
		             )
		           )
		         ORDER BY priority DESC, created_at DESC`
	} else {
		query = "SELECT " + adSelectCols + " FROM advertisements ORDER BY priority DESC, created_at DESC"
	}

	rows, err := r.DB.Query(ctx, query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch advertisements"})
		return
	}
	defer rows.Close()

	var listResults []models.AdvertisementResponse
	for rows.Next() {
		resp, err := scanAdRow(rows)
		if err != nil {
			continue
		}
		listResults = append(listResults, *resp)
	}

	if listResults == nil {
		listResults = []models.AdvertisementResponse{}
	}

	c.JSON(http.StatusOK, listResults)
}

func (r *AdvertisementsRouter) GetAdvertisement(c *gin.Context) {
	adID := c.Param("ad_id")
	ctx := context.Background()

	var row adScanRow
	err := r.DB.QueryRow(ctx, "SELECT "+adSelectCols+" FROM advertisements WHERE id = $1", adID).Scan(
		&row.ID, &row.Title, &row.MediaType, &row.ImageID, &row.VideoID,
		&row.DurationSeconds, &row.IsActive, &row.StartDate, &row.EndDate,
		&row.Priority, &row.CreatedAt, &row.UpdatedAt, &row.ShowImmediately)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Advertisement not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to fetch advertisement"})
		return
	}

	c.JSON(http.StatusOK, row.toResponse())
}

func (r *AdvertisementsRouter) CreateAdvertisement(c *gin.Context) {
	title := c.PostForm("title")
	mediaType := c.PostForm("media_type")
	if mediaType == "" {
		mediaType = "image"
	}
	durationStr := c.DefaultPostForm("duration_seconds", "10")
	durationSeconds := 10
	fmt.Sscanf(durationStr, "%d", &durationSeconds)
	isActive := c.DefaultPostForm("is_active", "true") == "true"
	showImmediately := c.DefaultPostForm("show_immediately", "true") == "true"
	startDate := c.PostForm("start_date")
	endDate := c.PostForm("end_date")
	priorityStr := c.DefaultPostForm("priority", "0")
	priority := 0
	fmt.Sscanf(priorityStr, "%d", &priority)

	var imageID, videoID *string

	// Handle image upload
	imageFile, imageHeader, err := c.Request.FormFile("image")
	if err == nil {
		defer imageFile.Close()
		contentType := imageHeader.Header.Get("Content-Type")
		if isVideoFile(imageHeader.Filename) {
			mediaType = "video"
		}
		if mediaType == "image" {
			id, err := uploadFile(imageFile, imageHeader.Filename, "images", contentType)
			if err == nil {
				imageID = &id
			}
		}
	}

	// Handle video upload
	videoFile, videoHeader, err := c.Request.FormFile("video")
	if err == nil {
		defer videoFile.Close()
		contentType := videoHeader.Header.Get("Content-Type")
		if isVideoFile(videoHeader.Filename) {
			mediaType = "video"
		}
		if mediaType == "video" {
			id, err := uploadFile(videoFile, videoHeader.Filename, "videos", contentType)
			if err == nil {
				videoID = &id
			}
		}
	}

	if showImmediately {
		startDate = ""
	}

	ctx := context.Background()
	var ret adScanRow

	err = r.DB.QueryRow(ctx,
		`INSERT INTO advertisements
		 (title, media_type, image_id, video_id, duration_seconds, is_active, show_immediately, start_date, end_date, priority)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 RETURNING `+adSelectCols,
		title, mediaType, imageID, videoID, durationSeconds, isActive, showImmediately,
		strOrNil(startDate), strOrNil(endDate), priority).Scan(
		&ret.ID, &ret.Title, &ret.MediaType, &ret.ImageID, &ret.VideoID,
		&ret.DurationSeconds, &ret.IsActive, &ret.StartDate, &ret.EndDate,
		&ret.Priority, &ret.CreatedAt, &ret.UpdatedAt, &ret.ShowImmediately)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to create advertisement"})
		return
	}

	c.JSON(http.StatusOK, ret.toResponse())
}

func (r *AdvertisementsRouter) UpdateAdvertisement(c *gin.Context) {
	adID := c.Param("ad_id")
	ctx := context.Background()

	// Check existing
	var existingImageID, existingVideoID *string
	var existingShowImmediately *bool
	err := r.DB.QueryRow(ctx, "SELECT image_id, video_id, show_immediately FROM advertisements WHERE id = $1", adID).Scan(
		&existingImageID, &existingVideoID, &existingShowImmediately)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Advertisement not found"})
		return
	}

	title := c.PostForm("title")
	mediaType := c.PostForm("media_type")
	durationStr := c.PostForm("duration_seconds")
	isActiveStr := c.PostForm("is_active")
	showImmediatelyStr := c.PostForm("show_immediately")
	startDate := c.PostForm("start_date")
	endDate := c.PostForm("end_date")
	priorityStr := c.PostForm("priority")

	newImageID := existingImageID
	newVideoID := existingVideoID

	// Handle image upload
	imageFile, imageHeader, err := c.Request.FormFile("image")
	if err == nil {
		defer imageFile.Close()
		if existingImageID != nil {
			deleteFile(*existingImageID)
		}
		contentType := imageHeader.Header.Get("Content-Type")
		id, err := uploadFile(imageFile, imageHeader.Filename, "images", contentType)
		if err == nil {
			newImageID = &id
		}
	}

	// Handle video upload
	videoFile, videoHeader, err := c.Request.FormFile("video")
	if err == nil {
		defer videoFile.Close()
		if existingVideoID != nil {
			deleteFile(*existingVideoID)
		}
		contentType := videoHeader.Header.Get("Content-Type")
		id, err := uploadFile(videoFile, videoHeader.Filename, "videos", contentType)
		if err == nil {
			newVideoID = &id
		}
	}

	effectiveShow := false
	if existingShowImmediately != nil {
		effectiveShow = *existingShowImmediately
	}
	if showImmediatelyStr != "" {
		effectiveShow = showImmediatelyStr == "true"
	}
	effectiveStart := startDate
	if effectiveShow {
		effectiveStart = ""
	}

	// Build dynamic update
	setClauses := []string{}
	args := []interface{}{}
	argIdx := 1

	if title != "" {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argIdx))
		args = append(args, title)
		argIdx++
	}
	if mediaType != "" {
		setClauses = append(setClauses, fmt.Sprintf("media_type = $%d", argIdx))
		args = append(args, mediaType)
		argIdx++
	}
	// Always update image/video IDs
	setClauses = append(setClauses, fmt.Sprintf("image_id = $%d", argIdx))
	args = append(args, newImageID)
	argIdx++
	setClauses = append(setClauses, fmt.Sprintf("video_id = $%d", argIdx))
	args = append(args, newVideoID)
	argIdx++

	if durationStr != "" {
		var dur int
		fmt.Sscanf(durationStr, "%d", &dur)
		setClauses = append(setClauses, fmt.Sprintf("duration_seconds = $%d", argIdx))
		args = append(args, dur)
		argIdx++
	}
	if isActiveStr != "" {
		setClauses = append(setClauses, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, isActiveStr == "true")
		argIdx++
	}
	setClauses = append(setClauses, fmt.Sprintf("show_immediately = $%d", argIdx))
	args = append(args, effectiveShow)
	argIdx++

	setClauses = append(setClauses, fmt.Sprintf("start_date = $%d", argIdx))
	args = append(args, strOrNil(effectiveStart))
	argIdx++

	if endDate != "" {
		setClauses = append(setClauses, fmt.Sprintf("end_date = $%d", argIdx))
		args = append(args, strOrNil(endDate))
		argIdx++
	}
	if priorityStr != "" {
		var pri int
		fmt.Sscanf(priorityStr, "%d", &pri)
		setClauses = append(setClauses, fmt.Sprintf("priority = $%d", argIdx))
		args = append(args, pri)
		argIdx++
	}

	setClauses = append(setClauses, "updated_at = NOW()")
	args = append(args, adID)

	query := fmt.Sprintf("UPDATE advertisements SET %s WHERE id = $%d RETURNING "+adSelectCols,
		joinStrings(setClauses, ", "), argIdx)

	var ret adScanRow

	err = r.DB.QueryRow(ctx, query, args...).Scan(
		&ret.ID, &ret.Title, &ret.MediaType, &ret.ImageID, &ret.VideoID,
		&ret.DurationSeconds, &ret.IsActive, &ret.StartDate, &ret.EndDate,
		&ret.Priority, &ret.CreatedAt, &ret.UpdatedAt, &ret.ShowImmediately)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to update advertisement"})
		return
	}

	c.JSON(http.StatusOK, ret.toResponse())
}

func (r *AdvertisementsRouter) DeleteAdvertisement(c *gin.Context) {
	adID := c.Param("ad_id")
	ctx := context.Background()

	var imageID, videoID *string
	err := r.DB.QueryRow(ctx, "SELECT image_id, video_id FROM advertisements WHERE id = $1", adID).Scan(&imageID, &videoID)
	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"detail": "Advertisement not found"})
		return
	}

	if imageID != nil {
		deleteFile(*imageID)
	}
	if videoID != nil {
		deleteFile(*videoID)
	}

	_, err = r.DB.Exec(ctx, "DELETE FROM advertisements WHERE id = $1", adID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to delete advertisement"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"detail": "Advertisement deleted"})
}

func (r *AdvertisementsRouter) MigrateDirectusFiles(c *gin.Context) {
	ctx := context.Background()

	rows, err := r.DB.Query(ctx, `
		SELECT a.id, a.image_id, a.video_id, df.filename_disk, df.type
		FROM advertisements a
		LEFT JOIN directus_files df ON df.id = a.image_id OR df.id = a.video_id
		WHERE (a.image_id IS NOT NULL OR a.video_id IS NOT NULL)`)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "Failed to query advertisements"})
		return
	}
	defer rows.Close()

	migrated := 0
	errors := []string{}

	for rows.Next() {
		var adID interface{}
		var imageID, videoID *string
		var filenameDisk, fileType *string

		err := rows.Scan(&adID, &imageID, &videoID, &filenameDisk, &fileType)
		if err != nil {
			errors = append(errors, fmt.Sprintf("scan error: %v", err))
			continue
		}

		if filenameDisk == nil || fileType == nil {
			continue
		}

		directusURL := buildDirectusAssetURL(fmt.Sprintf("%v", adID))
		if imageID != nil {
			directusURL = buildDirectusAssetURL(*imageID)
		} else if videoID != nil {
			directusURL = buildDirectusAssetURL(*videoID)
		}

		resp, err := http.Get(directusURL)
		if err != nil {
			errors = append(errors, fmt.Sprintf("download failed for %s: %v", fmt.Sprintf("%v", adID), err))
			continue
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			errors = append(errors, fmt.Sprintf("download returned %d for %s", resp.StatusCode, fmt.Sprintf("%v", adID)))
			continue
		}

		content, err := io.ReadAll(resp.Body)
		if err != nil {
			errors = append(errors, fmt.Sprintf("read failed for %s: %v", fmt.Sprintf("%v", adID), err))
			continue
		}

		ext := filepath.Ext(*filenameDisk)
		uniqueName := uuid.New().String()
		var folder string
		if strings.HasPrefix(*fileType, "video") {
			folder = "videos"
		} else {
			folder = "images"
		}
		storagePath := fmt.Sprintf("%s/%s%s", folder, uniqueName, ext)

		sb := supabase.NewAdminClient()
		err = sb.UploadFile(STORAGE_BUCKET, storagePath, content, *fileType)
		if err != nil {
			errors = append(errors, fmt.Sprintf("upload failed for %s: %v", fmt.Sprintf("%v", adID), err))
			continue
		}

		if imageID != nil {
			_, err = r.DB.Exec(ctx, "UPDATE advertisements SET image_id = NULL WHERE id = $1", adID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("db update failed for %s: %v", fmt.Sprintf("%v", adID), err))
				continue
			}
		} else if videoID != nil {
			_, err = r.DB.Exec(ctx, "UPDATE advertisements SET video_id = NULL WHERE id = $1", adID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("db update failed for %s: %v", fmt.Sprintf("%v", adID), err))
				continue
			}
		}

		migrated++
	}

	c.JSON(http.StatusOK, gin.H{
		"migrated": migrated,
		"errors":   errors,
	})
}

func (r *AdvertisementsRouter) ServeMedia(c *gin.Context) {
	fileID := c.Param("file_id")
	ctx := context.Background()

	r2c := r2.GetClient()
	if r2c == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"detail": "R2 not configured"})
		return
	}

	var filenameDisk string
	err := r.DB.QueryRow(ctx, "SELECT filename_disk FROM directus_files WHERE id = $1", fileID).Scan(&filenameDisk)
	if err != nil {
		exts := []string{".jpg", ".jpeg", ".png", ".gif", ".webp", ".mp4", ".webm", ".mov"}
		for _, ext := range exts {
			key := fileID + ext
			testData, testErr := r2c.Download(key)
			if testErr == nil && len(testData) > 0 {
				contentType := r2c.GetContentType(key)
				c.Header("Content-Type", contentType)
				c.Header("Cache-Control", "public, max-age=31536000, immutable")
				c.Data(http.StatusOK, contentType, testData)
				return
			}
		}
		keys, listErr := r2c.List(fileID)
		if listErr == nil && len(keys) > 0 {
			filenameDisk = keys[0]
		} else {
			c.JSON(http.StatusNotFound, gin.H{"detail": "File not found"})
			return
		}
	}

	contentType := r2c.GetContentType(filenameDisk)

	c.Header("Content-Type", contentType)
	c.Header("Cache-Control", "public, max-age=31536000, immutable")

	err = r2c.DownloadTo(filenameDisk, c.Writer)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"detail": "Failed to fetch file"})
		return
	}
}

func (r *AdvertisementsRouter) RegisterRoutes(router *gin.RouterGroup) {
	adGroup := router.Group("/advertisements")
	{
		adGroup.GET("/public/active", r.GetActiveAdvertisements)
		adGroup.GET("", auth.AuthMiddleware(r.DB), r.ListAdvertisements)
		adGroup.GET("/:ad_id", auth.AuthMiddleware(r.DB), r.GetAdvertisement)
		adGroup.POST("", auth.AuthMiddleware(r.DB), r.CreateAdvertisement)
		adGroup.PUT("/:ad_id", auth.AuthMiddleware(r.DB), r.UpdateAdvertisement)
		adGroup.DELETE("/:ad_id", auth.AuthMiddleware(r.DB), r.DeleteAdvertisement)
		adGroup.POST("/migrate-directus", auth.AuthMiddleware(r.DB), r.MigrateDirectusFiles)
	}

	router.GET("/media/:file_id", r.ServeMedia)
}

func strOrNil(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func timeNow() string {
	return time.Now().UTC().Format(time.RFC3339)
}
