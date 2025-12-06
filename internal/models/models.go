package models

import (
	"encoding/xml"
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

// Bucket represents a storage bucket with metadata
type Bucket struct {
	Name             string
	CreationTime     string
	LastModifiedTime string
	Status           string
}

// Object represents a stored object with metadata
type Object struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified string
}

// XML Response structures for S3 API compatibility

type ListAllMyBucketsResult struct {
	XMLName xml.Name `xml:"ListAllMyBucketsResult"`
	Xmlns   string   `xml:"xmlns,attr"`
	Owner   Owner    `xml:"Owner"`
	Buckets Buckets  `xml:"Buckets"`
}

type Owner struct {
	ID          string `xml:"ID"`
	DisplayName string `xml:"DisplayName"`
}

type Buckets struct {
	Bucket []BucketInfo `xml:"Bucket"`
}

type BucketInfo struct {
	Name         string `xml:"Name"`
	CreationDate string `xml:"CreationDate"`
}

type ErrorResponse struct {
	XMLName xml.Name `xml:"Error"`
	Code    string   `xml:"Code"`
	Message string   `xml:"Message"`
}

// Validation

var (
	bucketNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9.-]{1,61}[a-z0-9]$`)
	ipAddressRegex  = regexp.MustCompile(`^(\d{1,3}\.){3}\d{1,3}$`)
)

func IsValidBucketName(name string) bool {
	if len(name) < 3 || len(name) > 63 {
		return false
	}

	if !bucketNameRegex.MatchString(name) {
		return false
	}

	if ipAddressRegex.MatchString(name) {
		return false
	}

	if strings.Contains(name, "..") || strings.Contains(name, ".-") || strings.Contains(name, "-.") {
		return false
	}

	return true
}

func GenerateETag(key string, size int64) string {
	return fmt.Sprintf("%x-%d", len(key), size)
}

// Response helpers

func SendError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)

	errorResp := ErrorResponse{
		Code:    code,
		Message: message + "\n",
	}

	fmt.Fprint(w, xml.Header)
	xml.NewEncoder(w).Encode(errorResp)
	w.Write([]byte("\n"))
}

func SendXMLResponse(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(status)
	fmt.Fprint(w, xml.Header)
	xml.NewEncoder(w).Encode(data)
}
