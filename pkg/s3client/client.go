package s3client

import (
	"fmt"

	s3sdk "github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	sdk       *s3sdk.Client
	bucket    string
	publicURL string
}

func NewClient(endpoint, accessKey, secretKey, bucket, publicURL string) (*Client, error) {
	sdk, err := s3sdk.New(endpoint, &s3sdk.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: false,
	})
	if err != nil {
		return nil, fmt.Errorf("init S3 client: %w", err)
	}

	return &Client{
		sdk:       sdk,
		bucket:    bucket,
		publicURL: publicURL,
	}, nil
}

func (c *Client) GetDefaultAvatar() string {
	return fmt.Sprintf("https://mindleak.ru/%s/%s/defaultAvatar.svg", c.publicURL, c.bucket)
}

func (c *Client) GetDefaultCover() string {
	return fmt.Sprintf("https://mindleak.ru/%s/%s/cover-pic.jpg", c.publicURL, c.bucket)
}

func (c *Client) GetDefaultMedia() string {
	return fmt.Sprintf("https://mindleak.ru/%s/%s/default.jpg", c.publicURL, c.bucket)
}
