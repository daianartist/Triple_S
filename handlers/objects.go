package handlers

import (
	"io"
	"net/http"
	"path/filepath"
	"triple-s/storage"
	"triple-s/utils"
)

func UploadObject(baseDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			http.NotFound(w, r)
			return
		}

		bucket := r.URL.Path[1:] // /bucket/key
		key := filepath.Base(bucket)
		bucketName := filepath.Dir(bucket)

		data, err := io.ReadAll(r.Body)
		if err != nil {
			utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}

		contentType := r.Header.Get("Content-Type")
		if err := storage.SaveObject(bucketName, key, contentType, data, baseDir); err != nil {
			utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
			return
		}

		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Object uploaded"))
	}
}

func DeleteObjectHandler(baseDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}

		bucket := r.URL.Path[1:]
		key := filepath.Base(bucket)
		bucketName := filepath.Dir(bucket)

		bucketDir := filepath.Join(baseDir, bucketName)
		if err := storage.DeleteObject(bucketDir, key); err != nil {
			utils.WriteXMLError(w, http.StatusNotFound, "NoSuchKey", err.Error())
			return
		}

		w.WriteHeader(http.StatusNoContent)
	}
}
