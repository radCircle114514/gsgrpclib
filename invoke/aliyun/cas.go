package aliyun

import (
	"context"

	"github.com/pkg/errors"

	aliyun_rpc "github.com/iznilul/gsgrpclib/proto/aliyun"
)

// InvokeRpcListCertificateOrders lists CAS certificate orders/certs under the
// account. Empty filters fall back to the cloud defaults; pagination follows
// CurrentPage/ShowSize (1-based page number).
func InvokeRpcListCertificateOrders(ctx context.Context, keyword, orderType, status, resourceGroupID string, currentPage, showSize int32) (*aliyun_rpc.ListCertificateOrdersResponse, error) {
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.ListCertificateOrders(ctx, &aliyun_rpc.ListCertificateOrdersRequest{
		Keyword:         keyword,
		OrderType:       orderType,
		Status:          status,
		ResourceGroupId: resourceGroupID,
		CurrentPage:     currentPage,
		ShowSize:        showSize,
	})
}

// InvokeRpcGetCertificateDetail returns the metadata and public certificate
// material of one certificate. Private keys are never returned by the service.
func InvokeRpcGetCertificateDetail(ctx context.Context, certID int64, certFilter bool) (*aliyun_rpc.GetCertificateDetailResponse, error) {
	if certID == 0 {
		return nil, errors.New("certID must not be empty")
	}
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.GetCertificateDetail(ctx, &aliyun_rpc.GetCertificateDetailRequest{
		CertId:     certID,
		CertFilter: certFilter,
	})
}

// InvokeRpcDescribeCertificateState describes the validation/issue state of a
// certificate order (DNS validation records, file-validation content, etc.).
func InvokeRpcDescribeCertificateState(ctx context.Context, orderID int64) (*aliyun_rpc.DescribeCertificateStateResponse, error) {
	if orderID == 0 {
		return nil, errors.New("orderID must not be empty")
	}
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.DescribeCertificateState(ctx, &aliyun_rpc.DescribeCertificateStateRequest{
		OrderId: orderID,
	})
}

// InvokeRpcDeployCertificateInstance deploys a certificate to a cloud resource
// (SLB/CDN/WAF/ALB ...). service/instanceID identify the target; extraParams
// carries action-specific passthrough fields.
func InvokeRpcDeployCertificateInstance(ctx context.Context, certID int64, service, instanceID, name, status string, extraParams map[string]string) (*aliyun_rpc.DeployCertificateInstanceResponse, error) {
	if certID == 0 {
		return nil, errors.New("certID must not be empty")
	}
	if service == "" || instanceID == "" {
		return nil, errors.New("service and instanceID must not be empty")
	}
	c, closeFn, err := newOSSClient(ctx)
	if err != nil {
		return nil, err
	}
	defer closeFn()
	return c.DeployCertificateInstance(ctx, &aliyun_rpc.DeployCertificateInstanceRequest{
		CertId:      certID,
		Service:     service,
		InstanceId:  instanceID,
		Name:        name,
		Status:      status,
		ExtraParams: extraParams,
	})
}
