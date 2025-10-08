package s3

import (
	"context"
	"os"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/rs/zerolog/log"
)

// Minio represents a minio instance
type Minio struct {
	Client     *MinioClient
	BucketName string
	Location   string
}

// Your MinioClient interface (as defined before)
type S3Client interface {
	BucketExists(ctx context.Context, bucketName string) (bool, error)
	FPutObject(ctx context.Context, bucketName, objectName, filePath string, opts minio.PutObjectOptions) (minio.UploadInfo, error)
	ListObjects(ctx context.Context, bucketName string, opts minio.ListObjectsOptions) <-chan minio.ObjectInfo
	StatObject(ctx context.Context, bucketName, objectName string, opts minio.StatObjectOptions) (minio.ObjectInfo, error)
	RemoveObjects(ctx context.Context, bucketName string, objectsCh <-chan minio.ObjectInfo, opts minio.RemoveObjectsOptions) <-chan minio.RemoveObjectError
}
type MinioClient struct {
	Client *minio.Client
}

var _ S3Client = (*MinioClient)(nil)

func (r *MinioClient) BucketExists(ctx context.Context, bucketName string) (bool, error) {
	return r.Client.BucketExists(ctx, bucketName)
}

func (r *MinioClient) FPutObject(ctx context.Context, bucketName, objectName, filePath string, opts minio.PutObjectOptions) (minio.UploadInfo, error) {
	return r.Client.FPutObject(ctx, bucketName, objectName, filePath, opts)
}

func (r *MinioClient) ListObjects(ctx context.Context, bucketName string, opts minio.ListObjectsOptions) <-chan minio.ObjectInfo {
	return r.Client.ListObjects(ctx, bucketName, opts)
}

func (r *MinioClient) StatObject(ctx context.Context, bucketName, objectName string, opts minio.StatObjectOptions) (minio.ObjectInfo, error) {
	return r.Client.StatObject(ctx, bucketName, objectName, opts)
}

func (r *MinioClient) RemoveObjects(ctx context.Context, bucketName string, objectsCh <-chan minio.ObjectInfo, opts minio.RemoveObjectsOptions) <-chan minio.RemoveObjectError {
	return r.Client.RemoveObjects(ctx, bucketName, objectsCh, opts)
}

// New returns a new minio client
func New(ctx context.Context, endpoint, bucket, location string) (*Minio, error) {

	accessKeyID := os.Getenv("MINIO_KEY_ID")
	secretAccessKey := os.Getenv("MINIO_SECRET_KEY")
	useSSL := true

	// Initialize minio client object.
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		return nil, err
	}

	return &Minio{
		Client:     &MinioClient{Client: minioClient},
		BucketName: bucket,
		Location:   location,
	}, nil

}

// Upload recursively uploads all files at `location` to the `bucketName` s3 bucket
func (m *Minio) Upload(ctx context.Context, expires time.Time, timestamp, filePath string) error {

	// Check to see if we already own this bucket (which happens if you run this twice)
	_, err := m.Client.BucketExists(ctx, m.BucketName)
	if err != nil {
		return err
	}

	objectName := filepath.Join("vault", timestamp, filePath)

	// Upload the file with FPutObject
	if _, err := m.Client.FPutObject(
		ctx,
		m.BucketName,
		objectName,
		filePath,
		minio.PutObjectOptions{
			ContentType: "application/octet-stream",
			Expires:     expires,
		},
	); err != nil {
		log.Error().Err(err).Msgf("upload")
		return err
	}

	return nil
}

// Cleanup finds all expired objects (as defined per retention policy during creation)
// and removes them from the S3 bucket
func (m *Minio) Cleanup(ctx context.Context) error {

	objectsCh := make(chan minio.ObjectInfo)
	timenow := time.Now()

	// Send object names that are needed to be removed to objectsCh
	go func() {
		defer close(objectsCh)

		opts := minio.ListObjectsOptions{Recursive: true, WithVersions: true, WithMetadata: true, Prefix: "vault/"}
		for object := range m.Client.ListObjects(ctx, m.BucketName, opts) {
			if object.Err != nil {
				log.Error().Err(object.Err).Msg("get object")
				continue
			}

			// we have to call stat because the minio library
			// doesn't return the "expires" attribute on the ObjectInfo object
			info, err := m.Client.StatObject(ctx, m.BucketName, object.Key, minio.StatObjectOptions{})
			if err != nil {
				log.Error().Err(err).Msg("stat object")
				continue
			}

			// if expiration is after current time, send the object for deletion
			if timenow.After(info.Expires) {
				log.Debug().Msgf("removing: %s - timenow: %s, expires: %s", object.Key, timenow, info.Expires)
				objectsCh <- object
			}
		}
	}()

	// remove expired objects
	opts := minio.RemoveObjectsOptions{GovernanceBypass: true}
	for rErr := range m.Client.RemoveObjects(context.Background(), m.BucketName, objectsCh, opts) {
		log.Error().Err(rErr.Err).Msg("delete object")
		continue
	}

	return nil
}
