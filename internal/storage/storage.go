package storage

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"triple-s/internal/models"
)

// BucketStorage handles bucket metadata persistence
type BucketStorage struct {
	baseDir string
}

func NewBucketStorage(baseDir string) *BucketStorage {
	return &BucketStorage{baseDir: baseDir}
}

func (bs *BucketStorage) bucketsFile() string {
	return filepath.Join(bs.baseDir, "buckets.csv")
}

func (bs *BucketStorage) ReadAll() ([]models.Bucket, error) {
	file, err := os.Open(bs.bucketsFile())
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	buckets := make([]models.Bucket, 0, len(records))
	for _, record := range records {
		if len(record) >= 4 {
			buckets = append(buckets, models.Bucket{
				Name:             record[0],
				CreationTime:     record[1],
				LastModifiedTime: record[2],
				Status:           record[3],
			})
		}
	}

	return buckets, nil
}

func (bs *BucketStorage) WriteAll(buckets []models.Bucket) error {
	file, err := os.Create(bs.bucketsFile())
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, b := range buckets {
		record := []string{b.Name, b.CreationTime, b.LastModifiedTime, b.Status}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (bs *BucketStorage) Append(bucket models.Bucket) error {
	file, err := os.OpenFile(bs.bucketsFile(), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	record := []string{bucket.Name, bucket.CreationTime, bucket.LastModifiedTime, bucket.Status}
	return writer.Write(record)
}

func (bs *BucketStorage) Exists(bucketName string) bool {
	buckets, err := bs.ReadAll()
	if err != nil {
		return false
	}

	for _, b := range buckets {
		if b.Name == bucketName && b.Status == "active" {
			return true
		}
	}

	return false
}

func (bs *BucketStorage) BucketDir(bucketName string) string {
	return filepath.Join(bs.baseDir, bucketName)
}

// ObjectStorage handles object metadata persistence
type ObjectStorage struct {
	baseDir string
}

func NewObjectStorage(baseDir string) *ObjectStorage {
	return &ObjectStorage{baseDir: baseDir}
}

func (objStore *ObjectStorage) objectsFile(bucketName string) string {
	return filepath.Join(objStore.baseDir, bucketName, "objects.csv")
}

func (objStore *ObjectStorage) ReadAll(bucketName string) ([]models.Object, error) {
	file, err := os.Open(objStore.objectsFile(bucketName))
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, err
	}

	objects := make([]models.Object, 0, len(records))
	for _, record := range records {
		if len(record) >= 4 {
			var size int64
			fmt.Sscanf(record[1], "%d", &size)
			objects = append(objects, models.Object{
				Key:          record[0],
				Size:         size,
				ContentType:  record[2],
				LastModified: record[3],
			})
		}
	}

	return objects, nil
}

func (objStore *ObjectStorage) WriteAll(bucketName string, objects []models.Object) error {
	file, err := os.Create(objStore.objectsFile(bucketName))
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, obj := range objects {
		record := []string{obj.Key, fmt.Sprintf("%d", obj.Size), obj.ContentType, obj.LastModified}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return nil
}

func (objStore *ObjectStorage) Save(bucketName string, object models.Object) error {
	objects, err := objStore.ReadAll(bucketName)
	if err != nil && !objStore.IsNotExist(err) {
		return err
	}

	found := false
	for i, obj := range objects {
		if obj.Key == object.Key {
			objects[i] = object
			found = true
			break
		}
	}

	if !found {
		objects = append(objects, object)
	}

	return objStore.WriteAll(bucketName, objects)
}

func (objStore *ObjectStorage) Delete(bucketName, objectKey string) error {
	objects, err := objStore.ReadAll(bucketName)
	if err != nil {
		return err
	}

	newObjects := make([]models.Object, 0)
	for _, obj := range objects {
		if obj.Key != objectKey {
			newObjects = append(newObjects, obj)
		}
	}

	return objStore.WriteAll(bucketName, newObjects)
}

func (objStore *ObjectStorage) Get(bucketName, objectKey string) (*models.Object, error) {
	objects, err := objStore.ReadAll(bucketName)
	if err != nil {
		return nil, err
	}

	for _, obj := range objects {
		if obj.Key == objectKey {
			return &obj, nil
		}
	}

	return nil, fmt.Errorf("object not found")
}

func (objStore *ObjectStorage) ObjectPath(bucketName, objectKey string) string {
	return filepath.Join(objStore.baseDir, bucketName, objectKey)
}

func (objStore *ObjectStorage) IsNotExist(err error) bool {
	return os.IsNotExist(err)
}
