package aliyun

import (
	"context"

	"github.com/pkg/errors"

	"github.com/iznilul/gsgrpclib/client"
	aliyun_rpc "github.com/iznilul/gsgrpclib/proto/aliyun"
)

// newOSSClient dials the aliyun-service and returns a typed OSS-capable client
// plus a cleanup function. The connection follows the same per-call lifecycle
// and timeout policy as the generic dispatcher.
func newOSSClient(ctx context.Context) (aliyun_rpc.AliyunRPCClient, func(), error) {
	conn, err := client.InitAliyunRpcClientConn()
	if err != nil {
		return nil, nil, err
	}
	_, cancel := client.SetTimeout(ctx)
	return aliyun_rpc.NewAliyunRPCClient(conn), func() {
		cancel()
		_ = conn.Close()
	}, nil
}

// InvokeRpcListBuckets lists account buckets. Endpoint/regionId may be empty to
// use the service defaults.
func InvokeRpcListBuckets(ctx context.Context, prefix, marker string, maxKeys int32, endpoint, regionId string) (*aliyun_rpc.ListBucketsResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.ListBuckets(ctx, &aliyun_rpc.ListBucketsRequest{
		Endpoint: endpoint,
		RegionId: regionId,
		Prefix:   prefix,
		Marker:   marker,
		MaxKeys:  maxKeys,
	})
}

// InvokeRpcCreateBucket creates a bucket. acl is private|public-read|
// public-read-write (empty defaults to private); storageClass is optional.
func InvokeRpcCreateBucket(ctx context.Context, bucket, acl, storageClass, endpoint, regionId string) (*aliyun_rpc.BucketInfoResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.CreateBucket(ctx, &aliyun_rpc.CreateBucketRequest{
		Endpoint:     endpoint,
		RegionId:     regionId,
		Bucket:       bucket,
		Acl:          acl,
		StorageClass: storageClass,
	})
}

// InvokeRpcSetBucketACL applies a canned ACL to an existing bucket.
func InvokeRpcSetBucketACL(ctx context.Context, bucket, acl, endpoint, regionId string) (*aliyun_rpc.BucketInfoResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.SetBucketACL(ctx, &aliyun_rpc.SetBucketACLRequest{
		Endpoint: endpoint,
		RegionId: regionId,
		Bucket:   bucket,
		Acl:      acl,
	})
}

// InvokeRpcUploadObject uploads content to objectKey and returns the object's
// permanent and signed URLs. Pass bucket="" to use the service default bucket;
// signedURLExpirySec=0 uses the service default expiry.
func InvokeRpcUploadObject(ctx context.Context, bucket, objectKey string, content []byte, contentType string, metadata map[string]string, signedURLExpirySec int64, endpoint, regionId string) (*aliyun_rpc.UploadObjectResponse, error) {
	if len(content) == 0 {
		return nil, errors.New("content must not be empty")
	}
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.UploadObject(ctx, &aliyun_rpc.UploadObjectRequest{
		Endpoint:           endpoint,
		RegionId:           regionId,
		Bucket:             bucket,
		ObjectKey:          objectKey,
		Content:            content,
		ContentType:        contentType,
		Metadata:           metadata,
		SignedUrlExpirySec: signedURLExpirySec,
	})
}

// InvokeRpcGetObjectURL resolves the permanent and signed GET URL for an object.
func InvokeRpcGetObjectURL(ctx context.Context, bucket, objectKey string, expirySec int64, endpoint, regionId string) (*aliyun_rpc.ObjectURLResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.GetObjectURL(ctx, &aliyun_rpc.GetObjectURLRequest{
		Endpoint:  endpoint,
		RegionId:  regionId,
		Bucket:    bucket,
		ObjectKey: objectKey,
		ExpirySec: expirySec,
	})
}

// InvokeRpcDownloadObject downloads an object's bytes.
func InvokeRpcDownloadObject(ctx context.Context, bucket, objectKey, endpoint, regionId string) (*aliyun_rpc.DownloadObjectResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.DownloadObject(ctx, &aliyun_rpc.DownloadObjectRequest{
		Endpoint:  endpoint,
		RegionId:  regionId,
		Bucket:    bucket,
		ObjectKey: objectKey,
	})
}

// InvokeRpcListObjects lists objects in a bucket using v2 pagination.
func InvokeRpcListObjects(ctx context.Context, bucket, prefix, continuationToken, delimiter, startAfter string, maxKeys int32, endpoint, regionId string) (*aliyun_rpc.ListObjectsResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.ListObjects(ctx, &aliyun_rpc.ListObjectsRequest{
		Endpoint:          endpoint,
		RegionId:          regionId,
		Bucket:            bucket,
		Prefix:            prefix,
		ContinuationToken: continuationToken,
		MaxKeys:           maxKeys,
		Delimiter:         delimiter,
		StartAfter:        startAfter,
	})
}

// InvokeRpcDeleteObject deletes a single object.
func InvokeRpcDeleteObject(ctx context.Context, bucket, objectKey, endpoint, regionId string) (*aliyun_rpc.DeleteObjectResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.DeleteObject(ctx, &aliyun_rpc.DeleteObjectRequest{
		Endpoint:  endpoint,
		RegionId:  regionId,
		Bucket:    bucket,
		ObjectKey: objectKey,
	})
}

// InvokeRpcDoesObjectExist reports whether an object exists.
func InvokeRpcDoesObjectExist(ctx context.Context, bucket, objectKey, endpoint, regionId string) (*aliyun_rpc.DoesObjectExistResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.DoesObjectExist(ctx, &aliyun_rpc.DoesObjectExistRequest{
		Endpoint:  endpoint,
		RegionId:  regionId,
		Bucket:    bucket,
		ObjectKey: objectKey,
	})
}
