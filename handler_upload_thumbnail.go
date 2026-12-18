package main

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadThumbnail(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid ID", err)
		return
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't find JWT", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Couldn't validate JWT", err)
		return
	}

	fmt.Println("uploading thumbnail for video", videoID, "by user", userID)

	const maxMemory = 10 << 20
	r.ParseMultipartForm(maxMemory)

	file, header, err := r.FormFile("thumbnail")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse form file", err)
	}
	defer file.Close()

	contentType := header.Header.Get("Content-Type")
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse content type header", err)
	}
	var imageExtension string
	switch mediaType {
	case "image/png":
		imageExtension = "png"
	case "image/jpeg":
		imageExtension = "jpg"
	default:
		respondWithError(w, http.StatusBadRequest, "Invalid Content-Type header", err)
		return
	}

	imageData, err := io.ReadAll(file)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse form file", err)
	}
	video, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Unable to find video in db", err)
	} else if video.UserID != userID {
		respondWithError(w, http.StatusUnauthorized, "Not authorized to access the specified video", err)
	}

	// encode the image data to a string and store in the ThumbnailURL
	// create a new file  at the path: /assets/<videoID>.<file_extension>
	randBytes := make([]byte, 32)
	rand.Read(randBytes)
	fileName := base64.RawURLEncoding.EncodeToString(randBytes)
	imageRelPath := fmt.Sprintf("/%s.%s", fileName, imageExtension)
	imageFullFilePath := filepath.Join(cfg.assetsRoot, imageRelPath)
	imageFile, err := os.Create(imageFullFilePath)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to create file", err)
		return
	}

	// copy image data to new file
	reader := bytes.NewReader(imageData)
	_, err = io.Copy(imageFile, reader)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to write to file", err)
		return
	}

	thumbnailURL := fmt.Sprintf("http://localhost:%s/assets/%s.%s", cfg.port, fileName, imageExtension)
	video.ThumbnailURL = &thumbnailURL

	err = cfg.db.UpdateVideo(video)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Unable to update video in db", err)
	}

	respondWithJSON(w, http.StatusOK, video)
}
