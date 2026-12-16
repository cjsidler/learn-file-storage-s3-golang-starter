package main

import (
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerThumbnailGet(w http.ResponseWriter, r *http.Request) {
	videoIDString := r.PathValue("videoID")
	videoID, err := uuid.Parse(videoIDString)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid video ID", err)
		return
	}

	tn, err := cfg.db.GetVideo(videoID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Thumbnail not found", nil)
		return
	}

	var imageMediaType string
	var imgBase64Str string
	fmt.Sscanf(*tn.ThumbnailURL, "data:%s;base64,%s", &imageMediaType, &imgBase64Str)

	w.Header().Set("Content-Type", imageMediaType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", len(imgBase64Str)))

	_, err = w.Write([]byte(imgBase64Str))
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error writing response", err)
		return
	}
}
