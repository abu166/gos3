package models

import "time"

type ObjectMetadata struct {
	ObjectKey    string    `csv:"Key"`
	ContentType  string    `csv:"Content-Type"`
	Size         int64     `csv:"Size"`
	LastModified time.Time `csv:"LastModified"`
}
