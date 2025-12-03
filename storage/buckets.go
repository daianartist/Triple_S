package storage

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	BucketsCSV = "data/buckets.csv"
)

type BucketMeta struct {
	Name         string
	CreationTime string
	LastModified string
}

func ensureBucketsCSV() error {
	if _, err := os.Stat(BucketsCSV); os.IsNotExist(err) {
		f, err := os.Create(BucketsCSV)
		if err != nil {
			return err
		}
		f.Close()
	}
	return nil
}

func BucketExists(name string) bool {
	_ = ensureBucketsCSV()
	f, _ := os.Open(BucketsCSV)
	defer f.Close()

	r := csv.NewReader(f)
	for {
		row, err := r.Read()
		if err != nil {
			return false
		}
		if row[0] == name {
			return true
		}
	}
}

func CreateBucket(name string) error {
	if err := ensureBucketsCSV(); err != nil {
		return err
	}

	dir := filepath.Join("data", name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	f, err := os.OpenFile(BucketsCSV, os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	now := time.Now().Format(time.RFC3339)

	w := csv.NewWriter(f)
	if err := w.Write([]string{name, now, now}); err != nil {
		return err
	}
	w.Flush()

	return nil
}

func ListBuckets() ([]BucketMeta, error) {
	if err := ensureBucketsCSV(); err != nil {
		return nil, err
	}

	f, err := os.Open(BucketsCSV)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	var buckets []BucketMeta

	for {
		row, err := r.Read()
		if err != nil {
			break
		}
		if len(row) < 3 {
			continue
		}
		buckets = append(buckets, BucketMeta{
			Name:         row[0],
			CreationTime: row[1],
			LastModified: row[2],
		})
	}

	return buckets, nil
}

func IsBucketEmpty(name string) (bool, error) {
	dir := filepath.Join("data", name)

	entries, err := os.ReadDir(dir)
	if err != nil {
		return false, err
	}

	// Only objects.csv is allowed (empty)
	if len(entries) == 0 {
		return true, nil
	}
	if len(entries) == 1 && entries[0].Name() == "objects.csv" {
		return true, nil
	}

	return false, nil
}

func DeleteBucket(name string) error {
	// remove folder
	if err := os.RemoveAll(filepath.Join("data", name)); err != nil {
		return err
	}

	// remove from CSV
	return removeBucketFromCSV(name)
}

func removeBucketFromCSV(name string) error {
	if err := ensureBucketsCSV(); err != nil {
		return err
	}

	f, err := os.ReadFile(BucketsCSV)
	if err != nil {
		return err
	}

	lines := [][]string{}
	r := csv.NewReader(strings.NewReader(string(f)))

	for {
		row, err := r.Read()
		if err != nil {
			break
		}
		if row[0] != name {
			lines = append(lines, row)
		}
	}

	out, err := os.Create(BucketsCSV)
	if err != nil {
		return err
	}
	defer out.Close()

	w := csv.NewWriter(out)
	w.WriteAll(lines)
	return nil
}
