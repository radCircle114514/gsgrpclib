package aliyun

import (
	"context"

	"github.com/pkg/errors"

	aliyun_rpc "github.com/iznilul/gsgrpclib/proto/aliyun"
)

// InvokeRpcListManagedCertificates returns the status of every config-driven
// ACME managed certificate, plus whether the lifecycle worker is enabled.
func InvokeRpcListManagedCertificates(ctx context.Context) (*aliyun_rpc.ListManagedCertificatesResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.ListManagedCertificates(ctx, &aliyun_rpc.ListManagedCertificatesRequest{})
}

// InvokeRpcRenewCertificateNow forces an immediate issue/renew and deploy of the
// certificate whose CommonName matches primary.
func InvokeRpcRenewCertificateNow(ctx context.Context, primary string) (*aliyun_rpc.ManagedCertificateInfo, error) {
	if primary == "" {
		return nil, errors.New("primary must not be empty")
	}
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.RenewCertificateNow(ctx, &aliyun_rpc.RenewCertificateNowRequest{Primary: primary})
}
