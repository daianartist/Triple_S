package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"triple-s/internal/models"
	"triple-s/internal/storage"
)

type Server struct {
	bucketStorage *storage.BucketStorage
	objectStorage *storage.ObjectStorage
}

func NewServer(baseDir string) *Server {
	return &Server{
		bucketStorage: storage.NewBucketStorage(baseDir),
		objectStorage: storage.NewObjectStorage(baseDir),
	}
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	path := strings.Trim(r.URL.Path, "/")
	parts := strings.SplitN(path, "/", 2)

	if path == "" {
		if r.Method == http.MethodGet {
			s.listBuckets(w, r)
			return
		}
		models.SendError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "The specified method is not allowed against this resource")
		return
	}

	bucketName := parts[0]
	var objectKey string
	if len(parts) > 1 {
		objectKey = parts[1]
	}

	if objectKey == "" {
		switch r.Method {
		case http.MethodPut:
			s.createBucket(w, r, bucketName)
		case http.MethodDelete:
			s.deleteBucket(w, r, bucketName)
		default:
			models.SendError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "The specified method is not allowed against this resource")
		}
	} else {
		switch r.Method {
		case http.MethodPut:
			s.uploadObject(w, r, bucketName, objectKey)
		case http.MethodGet:
			s.retrieveObject(w, r, bucketName, objectKey)
		case http.MethodDelete:
			s.deleteObject(w, r, bucketName, objectKey)
		default:
			models.SendError(w, http.StatusMethodNotAllowed, "MethodNotAllowed", "The specified method is not allowed against this resource")
		}
	}
}

// Bucket handlers

func (s *Server) createBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	if !models.IsValidBucketName(bucketName) {
		models.SendError(w, http.StatusBadRequest, "InvalidBucketName", "The specified bucket is not valid")
		return
	}

	buckets, err := s.bucketStorage.ReadAll()
	if err != nil && !os.IsNotExist(err) {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	for _, b := range buckets {
		if b.Name == bucketName && b.Status == "active" {
			models.SendError(w, http.StatusConflict, "BucketAlreadyExists", "The requested bucket name is not available. The bucket namespace is shared by all users of the system. Please select a different name and try again.")
			return
		}
	}

	if err := os.MkdirAll(s.bucketStorage.BucketDir(bucketName), 0755); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	now := time.Now().UTC().Format(time.RFC3339)
	bucket := models.Bucket{
		Name:             bucketName,
		CreationTime:     now,
		LastModifiedTime: now,
		Status:           "active",
	}

	if err := s.bucketStorage.Append(bucket); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("\n"))
}

func (s *Server) listBuckets(w http.ResponseWriter, r *http.Request) {
	buckets, err := s.bucketStorage.ReadAll()
	if err != nil && !os.IsNotExist(err) {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	result := models.ListAllMyBucketsResult{
		Xmlns: "http://s3.amazonaws.com/doc/2006-03-01/",
		Owner: models.Owner{
			ID:          "triple-s-owner",
			DisplayName: "triple-s",
		},
		Buckets: models.Buckets{
			Bucket: make([]models.BucketInfo, 0, len(buckets)),
		},
	}

	for _, b := range buckets {
		if b.Status == "active" {
			result.Buckets.Bucket = append(result.Buckets.Bucket, models.BucketInfo{
				Name:         b.Name,
				CreationDate: b.CreationTime,
			})
		}
	}

	models.SendXMLResponse(w, http.StatusOK, result)
}

func (s *Server) deleteBucket(w http.ResponseWriter, r *http.Request, bucketName string) {
	buckets, err := s.bucketStorage.ReadAll()
	if err != nil && !os.IsNotExist(err) {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	found := false
	for _, b := range buckets {
		if b.Name == bucketName && b.Status == "active" {
			found = true
			break
		}
	}

	if !found {
		models.SendError(w, http.StatusNotFound, "NoSuchBucket", "The specified bucket does not exist")
		return
	}

	objects, err := s.objectStorage.ReadAll(bucketName)
	if err != nil && !os.IsNotExist(err) {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	if len(objects) > 0 {
		models.SendError(w, http.StatusConflict, "BucketNotEmpty", "The bucket you tried to delete is not empty")
		return
	}

	for i, b := range buckets {
		if b.Name == bucketName {
			buckets[i].Status = "deleted"
			buckets[i].LastModifiedTime = time.Now().UTC().Format(time.RFC3339)
			break
		}
	}

	if err := s.bucketStorage.WriteAll(buckets); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("\n"))
}

// Object handlers

func (s *Server) uploadObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	if !s.bucketStorage.Exists(bucketName) {
		models.SendError(w, http.StatusNotFound, "NoSuchBucket", "The specified bucket does not exist")
		return
	}

	objectPath := s.objectStorage.ObjectPath(bucketName, objectKey)
	if err := os.MkdirAll(filepath.Dir(objectPath), 0755); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	file, err := os.Create(objectPath)
	if err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}
	defer file.Close()

	size, err := io.Copy(file, r.Body)
	if err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	contentType := r.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	object := models.Object{
		Key:          objectKey,
		Size:         size,
		ContentType:  contentType,
		LastModified: time.Now().UTC().Format(time.RFC3339),
	}

	if err := s.objectStorage.Save(bucketName, object); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, models.GenerateETag(objectKey, size)))
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("\n"))
}

func (s *Server) retrieveObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	if !s.bucketStorage.Exists(bucketName) {
		models.SendError(w, http.StatusNotFound, "NoSuchBucket", "The specified bucket does not exist")
		return
	}

	object, err := s.objectStorage.Get(bucketName, objectKey)
	if err != nil {
		models.SendError(w, http.StatusNotFound, "NoSuchKey", "The specified key does not exist.")
		return
	}

	objectPath := s.objectStorage.ObjectPath(bucketName, objectKey)
	file, err := os.Open(objectPath)
	if err != nil {
		models.SendError(w, http.StatusNotFound, "NoSuchKey", "The specified key does not exist.")
		return
	}
	defer file.Close()

	w.Header().Set("Content-Type", object.ContentType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", object.Size))
	w.Header().Set("Last-Modified", object.LastModified)
	w.Header().Set("ETag", fmt.Sprintf(`"%s"`, models.GenerateETag(objectKey, object.Size)))
	w.Header().Set("Accept-Ranges", "bytes")
	w.WriteHeader(http.StatusOK)
	io.Copy(w, file)
	w.Write([]byte("\n"))
}

func (s *Server) deleteObject(w http.ResponseWriter, r *http.Request, bucketName, objectKey string) {
	if !s.bucketStorage.Exists(bucketName) {
		models.SendError(w, http.StatusNotFound, "NoSuchBucket", "The specified bucket does not exist")
		return
	}

	object, err := s.objectStorage.Get(bucketName, objectKey)
	if err != nil {
		models.SendError(w, http.StatusNotFound, "NoSuchKey", "The specified key does not exist.")
		return
	}

	objectPath := s.objectStorage.ObjectPath(bucketName, objectKey)
	if err := os.Remove(objectPath); err != nil && !os.IsNotExist(err) {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	if err := s.objectStorage.Delete(bucketName, object.Key); err != nil {
		models.SendError(w, http.StatusInternalServerError, "InternalError", "We encountered an internal error. Please try again.")
		return
	}

	w.WriteHeader(http.StatusNoContent)
	w.Write([]byte("\n"))
}
