package handlers

import (
	"encoding/xml"
	"net/http"
	"strings"
	"triple-s/models"
	"triple-s/storage"
	"triple-s/utils"
)

func BucketRouter(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/bucket/")
	if name == "" {
		utils.WriteXMLError(w, http.StatusBadRequest, "InvalidBucketName", "Bucket name is required")
		return
	}

	switch r.Method {
	case http.MethodPut:
		CreateBucket(w, r, name)
	case http.MethodDelete:
		DeleteBucket(w, r, name)
	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func CreateBucket(w http.ResponseWriter, r *http.Request, name string) {
	if !utils.ValidBucketName(name) {
		utils.WriteXMLError(w, http.StatusBadRequest, "InvalidBucketName", "Bucket name does not follow S3 conventions")
		return
	}

	if storage.BucketExists(name) {
		utils.WriteXMLError(w, http.StatusConflict, "BucketAlreadyExists", "Bucket already exists")
		return
	}

	if err := storage.CreateBucket(name); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("Bucket created"))
}

func DeleteBucket(w http.ResponseWriter, r *http.Request, name string) {
	if !storage.BucketExists(name) {
		utils.WriteXMLError(w, http.StatusNotFound, "NoSuchBucket", "Bucket not found")
		return
	}

	empty, err := storage.IsBucketEmpty(name)
	if err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}

	if !empty {
		utils.WriteXMLError(w, http.StatusConflict, "BucketNotEmpty", "Bucket is not empty")
		return
	}

	if err := storage.DeleteBucket(name); err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func ListBuckets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return
	}

	buckets, err := storage.ListBuckets()
	if err != nil {
		utils.WriteXMLError(w, http.StatusInternalServerError, "InternalError", err.Error())
		return
	}

	// Convert storage.BucketMeta → models.Bucket
	xmlBuckets := make([]models.Bucket, 0, len(buckets))
	for _, b := range buckets {
		xmlBuckets = append(xmlBuckets, models.Bucket{
			Name:         b.Name,
			CreationDate: b.CreationTime,
		})
	}

	resp := models.ListAllMyBucketsResult{
		Owner: models.Owner{
			ID:          "0000000000000000",
			DisplayName: "local-user",
		},
		Buckets: xmlBuckets,
	}

	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	_ = xml.NewEncoder(w).Encode(resp)
}
