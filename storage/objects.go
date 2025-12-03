package storage

import (
	"encoding/csv"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

type ObjectMeta struct {
	Key          string
	Size         int64
	ContentType  string
	LastModified string
}

func getObjectsCSV(bucketDir string) string {
	return filepath.Join(bucketDir, "objects.csv")
}

// SaveObject saves the file and updates objects.csv
func SaveObject(bucket, key, contentType string, data []byte, baseDir string) error {
	bucketDir := filepath.Join(baseDir, bucket)
	if _, err := os.Stat(bucketDir); os.IsNotExist(err) {
		return errors.New("bucket does not exist")
	}

	filePath := filepath.Join(bucketDir, key)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return err
	}

	metaFile := getObjectsCSV(bucketDir)
	f, err := os.OpenFile(metaFile, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	records := [][]string{}
	r := csv.NewReader(f)
	if existingRecords, err := r.ReadAll(); err == nil {
		records = existingRecords
	}

	// Remove old record if exists
	newRecords := [][]string{}
	for _, rec := range records {
		if len(rec) > 0 && rec[0] != key {
			newRecords = append(newRecords, rec)
		}
	}

	newRecords = append(newRecords, []string{
		key,
		strconv.FormatInt(int64(len(data)), 10),
		contentType,
		time.Now().UTC().Format(time.RFC3339),
	})

	f.Seek(0, 0)
	f.Truncate(0)
	w := csv.NewWriter(f)
	if err := w.WriteAll(newRecords); err != nil {
		return err
	}

	return nil
}

// ListObjects returns all objects in a bucket
func ListObjects(bucketDir string) ([]ObjectMeta, error) {
	metaFile := getObjectsCSV(bucketDir)
	if _, err := os.Stat(metaFile); os.IsNotExist(err) {
		return []ObjectMeta{}, nil
	}

	f, err := os.Open(metaFile)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}

	var objs []ObjectMeta
	for _, row := range rows {
		if len(row) < 4 {
			continue
		}
		size, _ := strconv.ParseInt(row[1], 10, 64)
		objs = append(objs, ObjectMeta{
			Key:          row[0],
			Size:         size,
			ContentType:  row[2],
			LastModified: row[3],
		})
	}
	return objs, nil
}

// DeleteObject removes the file and updates CSV
func DeleteObject(bucketDir, key string) error {
	filePath := filepath.Join(bucketDir, key)
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return errors.New("object does not exist")
	}
	if err := os.Remove(filePath); err != nil {
		return err
	}

	// Update CSV
	metaFile := getObjectsCSV(bucketDir)
	f, err := os.OpenFile(metaFile, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	r := csv.NewReader(f)
	rows, _ := r.ReadAll()
	newRows := [][]string{}
	for _, row := range rows {
		if row[0] != key {
			newRows = append(newRows, row)
		}
	}

	f.Seek(0, 0)
	f.Truncate(0)
	w := csv.NewWriter(f)
	w.WriteAll(newRows)
	return nil
}
