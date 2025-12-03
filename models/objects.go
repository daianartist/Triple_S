package models

type Object struct {
	Key          string `xml:"Key"`
	Size         int64  `xml:"Size"`
	ContentType  string `xml:"ContentType"`
	LastModified string `xml:"LastModified"`
}

type ListObjectsResult struct {
	XMLName string   `xml:"ListBucketResult"`
	Name    string   `xml:"Name"`
	Objects []Object `xml:"Contents"`
}
