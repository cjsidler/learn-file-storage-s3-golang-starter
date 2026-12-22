package main

import (
	"mime"
	"net/http"

	"github.com/bootdotdev/learn-file-storage-s3-golang-starter/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerUploadVideo(w http.ResponseWriter, r *http.Request) {
	// Restrict upload size to 1 GB
	r.Body = http.MaxBytesReader(w, r.Body, 1<<30)

	videoID, err := uuid.Parse(r.PathValue("videoID"))
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse videoID", err)
	}

	bearerToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to validate auth token", err)
	}

	userID, err := auth.ValidateJWT(bearerToken, cfg.jwtSecret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unable to validate auth token", err)
	}

	// get video metadata from db, verify video owner, and verify video media type is mp4
	video, err := cfg.db.GetVideo(videoID)
	if err != nil || video.UserID != userID {
		respondWithError(w, http.StatusNotFound, "Video with the provided ID does not exist or you are not the owner", err)
	}
	videoFile, videoFileHeader, err := r.FormFile("video")
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Unable to parse video file", err)
	}
	defer videoFile.Close()
	mediaType, _, err := mime.ParseMediaType(videoFileHeader.Header.Get("Content-Type"))
	if err != nil || mediaType != "video/mp4" {
		respondWithError(w, http.StatusBadRequest, "Error parsing media type. Video must be of type video/mp4", err)
	}

	// todo - save uploaded file to a temp file on disk
	// todo - upload file to S3
	// todo - save video's URL to the video metadata in db

}
