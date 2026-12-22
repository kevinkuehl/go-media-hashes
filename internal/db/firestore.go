package db

import (
	"context"
	"fmt"

	"cloud.google.com/go/firestore"
	"github.com/kevinkuehl/go-media-hashes/internal/hashing"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	GoogleCloudProjectId  = "io-ktlx-archive-1"
	FirestoreDatabaseId   = "media-file-hashes"
	FirestoreCollectionId = "media-file-hashes"
	Sha256HashBase64Field = "sha256_hash_base64"
	Md5HashBase64Field    = "md5_hash_base64"
)

func NewFileHashesFromDatabase(ctx context.Context, client *firestore.Client, fileName string) (*hashing.FileHashes, error) {
	snapshot, err := client.Collection(FirestoreCollectionId).Doc(fileName).Get(ctx)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return nil, fmt.Errorf("file name of '%s' does not exist in database", fileName)
		}
		return nil, err
	}

	hashes := &hashing.FileHashes{FileName: fileName}
	snapshotData := snapshot.Data()

	base64hash, ok := snapshotData[Sha256HashBase64Field].(string)
	if !ok {
		return nil, fmt.Errorf("failed to convert %s field to string", Sha256HashBase64Field)
	}
	hashes.Sha256Base64Hash = base64hash

	base64hash, ok = snapshotData[Md5HashBase64Field].(string)
	if !ok {
		return nil, fmt.Errorf("failed to convert %s field to string", Md5HashBase64Field)
	}
	hashes.Md5Base64Hash = base64hash

	return hashes, nil
}
