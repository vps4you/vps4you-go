package vps4you

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
)

type AccountService struct{ client *Client }

func (s *AccountService) Get(ctx context.Context) (*SingleResponse[Account], error) {
	var out SingleResponse[Account]
	if err := s.client.Do(ctx, http.MethodGet, "/account", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type CatalogService struct{ client *Client }

func (s *CatalogService) Health(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/health", nil, nil, &out, nil, false); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *CatalogService) OpenAPI(ctx context.Context) (string, error) {
	var out string
	if err := s.client.Do(ctx, http.MethodGet, "/openapi.yaml", nil, nil, &out, nil, false); err != nil {
		return "", err
	}
	return out, nil
}

func (s *CatalogService) Packages(ctx context.Context, pkgType, subtype string, opts *ListOptions) (*ListResponse[map[string]any], error) {
	q := paginationQuery(opts)
	if pkgType != "" {
		q.Set("type", pkgType)
	}
	if subtype != "" {
		q.Set("subtype", subtype)
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/packages", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *CatalogService) Templates(ctx context.Context, packageID, serviceID int, opts *ListOptions) (*ListResponse[map[string]any], error) {
	q := paginationQuery(opts)
	if packageID > 0 {
		q.Set("package_id", strconv.Itoa(packageID))
	}
	if serviceID > 0 {
		q.Set("service_id", strconv.Itoa(serviceID))
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/templates", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type BillingService struct{ client *Client }

func (s *BillingService) Balance(ctx context.Context, currency string) (map[string]any, error) {
	q := url.Values{}
	if currency != "" {
		q.Set("currency", currency)
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/billing/balance", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *BillingService) Invoices(ctx context.Context, opts *ListOptions) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/billing/invoices", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) Transactions(ctx context.Context, currency string, serviceID int, opts *ListOptions) (*ListResponse[map[string]any], error) {
	q := paginationQuery(opts)
	if currency != "" {
		q.Set("currency", currency)
	}
	if serviceID > 0 {
		q.Set("service_id", strconv.Itoa(serviceID))
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/billing/transactions", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) GetProtection(ctx context.Context) (*SingleResponse[map[string]any], error) {
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/billing/protection", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) UpdateProtection(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[map[string]any], error) {
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodPatch, "/billing/protection", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) ListAutoRenewal(ctx context.Context, opts *ListOptions) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/billing/auto-renewal", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) SetAutoRenewal(ctx context.Context, serviceID any, body map[string]any, opts *RequestOptions) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(serviceID, "serviceID")
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodPut, "/billing/auto-renewal/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) DeleteAutoRenewal(ctx context.Context, serviceID any, opts *RequestOptions) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(serviceID, "serviceID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodDelete, "/billing/auto-renewal/"+seg, nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *BillingService) ListAlerts(ctx context.Context, opts *ListOptions) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/billing/alerts", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type ActionsService struct{ client *Client }

func (s *ActionsService) List(ctx context.Context, status, resourceType string, opts *ListOptions) (*ListResponse[Action], error) {
	q := paginationQuery(opts)
	if status != "" {
		q.Set("status", status)
	}
	if resourceType != "" {
		q.Set("resource_type", resourceType)
	}
	var out ListResponse[Action]
	if err := s.client.Do(ctx, http.MethodGet, "/actions", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ActionsService) Get(ctx context.Context, actionID string) (*Action, error) {
	seg, err := EncodeSegment(actionID, "actionID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Action]
	if err := s.client.Do(ctx, http.MethodGet, "/actions/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

type VPSService struct{ client *Client }

func (s *VPSService) List(ctx context.Context, opts *ListOptions) (*ListResponse[VPS], error) {
	var out ListResponse[VPS]
	if err := s.client.Do(ctx, http.MethodGet, "/vps", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VPSService) Get(ctx context.Context, id any) (*VPS, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[VPS]
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out.Data, nil
}

func (s *VPSService) Quote(ctx context.Context, body map[string]any) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/vps/quote", nil, body, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/vps", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPatch, "/vps/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) Delete(ctx context.Context, id any, opts *RequestOptions) (*ActionResponse, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out ActionResponse
	if err := s.client.Do(ctx, http.MethodDelete, "/vps/"+seg, nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VPSService) Power(ctx context.Context, id any, command string, opts *RequestOptions) (*ActionResponse, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	body := map[string]any{"command": command}
	if opts != nil && opts.DryRun {
		body["dry_run"] = true
	}
	var out ActionResponse
	if err := s.client.Do(ctx, http.MethodPost, "/vps/"+seg+"/power", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VPSService) Reinstall(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*ActionResponse, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out ActionResponse
	if err := s.client.Do(ctx, http.MethodPost, "/vps/"+seg+"/reinstall", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VPSService) Metrics(ctx context.Context, id any, timeframe, cf string) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	q := url.Values{}
	if timeframe != "" {
		q.Set("timeframe", timeframe)
	}
	if cf != "" {
		q.Set("cf", cf)
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/metrics", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) IPs(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/ips", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) GetFirewall(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/firewall", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) SetFirewall(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPut, "/vps/"+seg+"/firewall", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) DeleteFirewall(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/vps/"+seg+"/firewall", nil, nil, nil, opts, true)
}

func (s *VPSService) DDoSLogs(ctx context.Context, id any, days int, opts *ListOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	q := paginationQuery(opts)
	if days > 0 {
		q.Set("days", strconv.Itoa(days))
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/ddos-logs", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) ListISO(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/iso", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) MountISO(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/vps/"+seg+"/iso", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *VPSService) UnmountISO(ctx context.Context, id any, uploadID int, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "vpsID")
	if err != nil {
		return err
	}
	q := url.Values{}
	if uploadID > 0 {
		q.Set("upload_id", strconv.Itoa(uploadID))
	}
	return s.client.Do(ctx, http.MethodDelete, "/vps/"+seg+"/iso", q, nil, nil, opts, true)
}

type DomainsService struct{ client *Client }

func (s *DomainsService) List(ctx context.Context, opts *ListOptions) (*ListResponse[Domain], error) {
	var out ListResponse[Domain]
	if err := s.client.Do(ctx, http.MethodGet, "/domains", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DomainsService) Check(ctx context.Context, domain string) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/domains/check", nil, map[string]any{"domain": domain}, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *DomainsService) Get(ctx context.Context, id any) (*SingleResponse[Domain], error) {
	seg, err := EncodeSegment(id, "domainID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Domain]
	if err := s.client.Do(ctx, http.MethodGet, "/domains/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DomainsService) GetNameservers(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "domainID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/domains/"+seg+"/nameservers", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *DomainsService) UpdateNameservers(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*ActionResponse, error) {
	seg, err := EncodeSegment(id, "domainID")
	if err != nil {
		return nil, err
	}
	var out ActionResponse
	if err := s.client.Do(ctx, http.MethodPut, "/domains/"+seg+"/nameservers", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DomainsService) GetDNSSEC(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "domainID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/domains/"+seg+"/dnssec", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *DomainsService) GetAuthcode(ctx context.Context, id any) (map[string]any, error) {
	seg, err := EncodeSegment(id, "domainID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/domains/"+seg+"/authcode", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

type DNSService struct{ client *Client }

func (s *DNSService) List(ctx context.Context, domainID any, opts *ListOptions) (*ListResponse[DNSRecord], error) {
	seg, err := EncodeSegment(domainID, "domainID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[DNSRecord]
	if err := s.client.Do(ctx, http.MethodGet, "/domains/"+seg+"/dns", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DNSService) Create(ctx context.Context, domainID any, record DNSRecord, opts *RequestOptions) (*SingleResponse[DNSRecord], error) {
	seg, err := EncodeSegment(domainID, "domainID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[DNSRecord]
	if err := s.client.Do(ctx, http.MethodPost, "/domains/"+seg+"/dns", nil, record, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DNSService) Update(ctx context.Context, domainID, recordID any, record DNSRecord, opts *RequestOptions) (*SingleResponse[DNSRecord], error) {
	dSeg, err := EncodeSegment(domainID, "domainID")
	if err != nil {
		return nil, err
	}
	rSeg, err := EncodeSegment(recordID, "recordID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[DNSRecord]
	if err := s.client.Do(ctx, http.MethodPatch, "/domains/"+dSeg+"/dns/"+rSeg, nil, record, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *DNSService) Delete(ctx context.Context, domainID, recordID any, opts *RequestOptions) error {
	dSeg, err := EncodeSegment(domainID, "domainID")
	if err != nil {
		return err
	}
	rSeg, err := EncodeSegment(recordID, "recordID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/domains/"+dSeg+"/dns/"+rSeg, nil, nil, nil, opts, true)
}

type WebService struct{ client *Client }

func (s *WebService) List(ctx context.Context, opts *ListOptions) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/web", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebService) Get(ctx context.Context, id any) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "webID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/web/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebService) AppsCatalog(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodGet, "/web/apps/catalog", nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return out, nil
}

type S3Service struct{ client *Client }

func (s *S3Service) List(ctx context.Context, opts *ListOptions) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/s3", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *S3Service) ListBuckets(ctx context.Context, id any, opts *ListOptions) (*ListResponse[S3Bucket], error) {
	seg, err := EncodeSegment(id, "s3ID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[S3Bucket]
	if err := s.client.Do(ctx, http.MethodGet, "/s3/"+seg+"/buckets", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *S3Service) CreateBucket(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[S3Bucket], error) {
	seg, err := EncodeSegment(id, "s3ID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[S3Bucket]
	if err := s.client.Do(ctx, http.MethodPost, "/s3/"+seg+"/buckets", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *S3Service) DeleteBucket(ctx context.Context, id any, bucket string, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "s3ID")
	if err != nil {
		return err
	}
	bSeg, err := EncodeSegment(bucket, "bucket")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/s3/"+seg+"/buckets/"+bSeg, nil, nil, nil, opts, true)
}

type VPNService struct{ client *Client }

func (s *VPNService) List(ctx context.Context, opts *ListOptions) (*ListResponse[VPN], error) {
	var out ListResponse[VPN]
	if err := s.client.Do(ctx, http.MethodGet, "/vpn", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *VPNService) Get(ctx context.Context, id any) (*SingleResponse[VPN], error) {
	seg, err := EncodeSegment(id, "vpnID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[VPN]
	if err := s.client.Do(ctx, http.MethodGet, "/vpn/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type SSHKeysService struct{ client *Client }

func (s *SSHKeysService) List(ctx context.Context, opts *ListOptions) (*ListResponse[SSHKey], error) {
	var out ListResponse[SSHKey]
	if err := s.client.Do(ctx, http.MethodGet, "/ssh-keys", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SSHKeysService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[SSHKey], error) {
	var out SingleResponse[SSHKey]
	if err := s.client.Do(ctx, http.MethodPost, "/ssh-keys", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SSHKeysService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "sshKeyID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/ssh-keys/"+seg, nil, nil, nil, opts, true)
}

func (s *SSHKeysService) SetDefault(ctx context.Context, id any, opts *RequestOptions) (*SingleResponse[SSHKey], error) {
	seg, err := EncodeSegment(id, "sshKeyID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[SSHKey]
	if err := s.client.Do(ctx, http.MethodPost, "/ssh-keys/"+seg+"/default", nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type CloudInitService struct{ client *Client }

func (s *CloudInitService) List(ctx context.Context, opts *ListOptions) (*ListResponse[CloudInitProfile], error) {
	var out ListResponse[CloudInitProfile]
	if err := s.client.Do(ctx, http.MethodGet, "/cloud-init-profiles", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *CloudInitService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[CloudInitProfile], error) {
	var out SingleResponse[CloudInitProfile]
	if err := s.client.Do(ctx, http.MethodPost, "/cloud-init-profiles", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *CloudInitService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[CloudInitProfile], error) {
	seg, err := EncodeSegment(id, "profileID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[CloudInitProfile]
	if err := s.client.Do(ctx, http.MethodPatch, "/cloud-init-profiles/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *CloudInitService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "profileID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/cloud-init-profiles/"+seg, nil, nil, nil, opts, true)
}

type WebhooksService struct{ client *Client }

func (s *WebhooksService) List(ctx context.Context, opts *ListOptions) (*ListResponse[Webhook], error) {
	var out ListResponse[Webhook]
	if err := s.client.Do(ctx, http.MethodGet, "/webhooks", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebhooksService) Create(ctx context.Context, body map[string]any) (*SingleResponse[Webhook], error) {
	var out SingleResponse[Webhook]
	if err := s.client.Do(ctx, http.MethodPost, "/webhooks", nil, body, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebhooksService) Update(ctx context.Context, id any, body map[string]any) (*SingleResponse[Webhook], error) {
	seg, err := EncodeSegment(id, "webhookID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Webhook]
	if err := s.client.Do(ctx, http.MethodPatch, "/webhooks/"+seg, nil, body, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *WebhooksService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "webhookID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/webhooks/"+seg, nil, nil, nil, opts, true)
}

func (s *WebhooksService) Test(ctx context.Context, id any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "webhookID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/webhooks/"+seg+"/test", nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *WebhooksService) Deliveries(ctx context.Context, id any, opts *ListOptions) (*ListResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "webhookID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/webhooks/"+seg+"/deliveries", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type TokensService struct{ client *Client }

func (s *TokensService) List(ctx context.Context, includeRevoked *bool, opts *ListOptions) (*ListResponse[APIToken], error) {
	q := paginationQuery(opts)
	if includeRevoked != nil {
		q.Set("include_revoked", strconv.FormatBool(*includeRevoked))
	}
	var out ListResponse[APIToken]
	if err := s.client.Do(ctx, http.MethodGet, "/tokens", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *TokensService) Create(ctx context.Context, body map[string]any) (*SingleResponse[APIToken], error) {
	var out SingleResponse[APIToken]
	if err := s.client.Do(ctx, http.MethodPost, "/tokens", nil, body, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *TokensService) Revoke(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "tokenID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/tokens/"+seg, nil, nil, nil, opts, true)
}

type AuditService struct{ client *Client }

func (s *AuditService) List(ctx context.Context, params url.Values) (*ListResponse[map[string]any], error) {
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/audit-log", params, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

type OrganizationsService struct{ client *Client }

func (s *OrganizationsService) List(ctx context.Context, opts *ListOptions) (*ListResponse[Organization], error) {
	var out ListResponse[Organization]
	if err := s.client.Do(ctx, http.MethodGet, "/organizations", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) Get(ctx context.Context, id any) (*SingleResponse[Organization], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Organization]
	if err := s.client.Do(ctx, http.MethodGet, "/organizations/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[Organization], error) {
	var out SingleResponse[Organization]
	if err := s.client.Do(ctx, http.MethodPost, "/organizations", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[Organization], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Organization]
	if err := s.client.Do(ctx, http.MethodPatch, "/organizations/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/organizations/"+seg, nil, nil, nil, opts, true)
}

func (s *OrganizationsService) ListMembers(ctx context.Context, id any, opts *ListOptions) (*ListResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/organizations/"+seg+"/members", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) UpdateMember(ctx context.Context, id, memberID any, body map[string]any, opts *RequestOptions) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	mSeg, err := EncodeSegment(memberID, "memberID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodPatch, "/organizations/"+seg+"/members/"+mSeg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) RemoveMember(ctx context.Context, id, memberID any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return err
	}
	mSeg, err := EncodeSegment(memberID, "memberID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/organizations/"+seg+"/members/"+mSeg, nil, nil, nil, opts, true)
}

func (s *OrganizationsService) ListInvitations(ctx context.Context, id any, pendingOnly *bool, opts *ListOptions) (*ListResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	q := paginationQuery(opts)
	if pendingOnly != nil {
		q.Set("pending_only", strconv.FormatBool(*pendingOnly))
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/organizations/"+seg+"/invitations", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) CreateInvitation(ctx context.Context, id any, body map[string]any) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodPost, "/organizations/"+seg+"/invitations", nil, body, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *OrganizationsService) DeleteInvitation(ctx context.Context, id, inviteID any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "orgID")
	if err != nil {
		return err
	}
	iSeg, err := EncodeSegment(inviteID, "inviteID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/organizations/"+seg+"/invitations/"+iSeg, nil, nil, nil, opts, true)
}

type ProjectsService struct{ client *Client }

func (s *ProjectsService) List(ctx context.Context, orgID int, opts *ListOptions) (*ListResponse[Project], error) {
	q := paginationQuery(opts)
	if orgID > 0 {
		q.Set("org_id", strconv.Itoa(orgID))
	}
	var out ListResponse[Project]
	if err := s.client.Do(ctx, http.MethodGet, "/projects", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) Get(ctx context.Context, id any) (*SingleResponse[Project], error) {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Project]
	if err := s.client.Do(ctx, http.MethodGet, "/projects/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[Project], error) {
	var out SingleResponse[Project]
	if err := s.client.Do(ctx, http.MethodPost, "/projects", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[Project], error) {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Project]
	if err := s.client.Do(ctx, http.MethodPatch, "/projects/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/projects/"+seg, nil, nil, nil, opts, true)
}

func (s *ProjectsService) ListResources(ctx context.Context, id any, opts *ListOptions) (*ListResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodGet, "/projects/"+seg+"/resources", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) AssignResource(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[map[string]any], error) {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[map[string]any]
	if err := s.client.Do(ctx, http.MethodPost, "/projects/"+seg+"/resources", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *ProjectsService) RemoveResource(ctx context.Context, id, serviceID any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "projectID")
	if err != nil {
		return err
	}
	sSeg, err := EncodeSegment(serviceID, "serviceID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/projects/"+seg+"/resources/"+sSeg, nil, nil, nil, opts, true)
}

type SnapshotsService struct{ client *Client }

func (s *SnapshotsService) List(ctx context.Context, vpsID int, opts *ListOptions) (*ListResponse[Snapshot], error) {
	q := paginationQuery(opts)
	if vpsID > 0 {
		q.Set("vps_id", strconv.Itoa(vpsID))
	}
	var out ListResponse[Snapshot]
	if err := s.client.Do(ctx, http.MethodGet, "/snapshots", q, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SnapshotsService) ListForVPS(ctx context.Context, vpsID any, opts *ListOptions) (*ListResponse[Snapshot], error) {
	seg, err := EncodeSegment(vpsID, "vpsID")
	if err != nil {
		return nil, err
	}
	var out ListResponse[Snapshot]
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+seg+"/snapshots", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SnapshotsService) Get(ctx context.Context, vpsID, snapshotID any) (*SingleResponse[Snapshot], error) {
	vSeg, err := EncodeSegment(vpsID, "vpsID")
	if err != nil {
		return nil, err
	}
	sSeg, err := EncodeSegment(snapshotID, "snapshotID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[Snapshot]
	if err := s.client.Do(ctx, http.MethodGet, "/vps/"+vSeg+"/snapshots/"+sSeg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *SnapshotsService) Create(ctx context.Context, vpsID any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(vpsID, "vpsID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/vps/"+seg+"/snapshots", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SnapshotsService) Restore(ctx context.Context, vpsID, snapshotID any, opts *RequestOptions) (map[string]any, error) {
	vSeg, err := EncodeSegment(vpsID, "vpsID")
	if err != nil {
		return nil, err
	}
	sSeg, err := EncodeSegment(snapshotID, "snapshotID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/vps/"+vSeg+"/snapshots/"+sSeg+"/restore", nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *SnapshotsService) Delete(ctx context.Context, vpsID, snapshotID any, opts *RequestOptions) error {
	vSeg, err := EncodeSegment(vpsID, "vpsID")
	if err != nil {
		return err
	}
	sSeg, err := EncodeSegment(snapshotID, "snapshotID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/vps/"+vSeg+"/snapshots/"+sSeg, nil, nil, nil, opts, true)
}

type GoldenImagesService struct{ client *Client }

func (s *GoldenImagesService) List(ctx context.Context, opts *ListOptions) (*ListResponse[GoldenImage], error) {
	var out ListResponse[GoldenImage]
	if err := s.client.Do(ctx, http.MethodGet, "/golden-images", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GoldenImagesService) Get(ctx context.Context, id any) (*SingleResponse[GoldenImage], error) {
	seg, err := EncodeSegment(id, "imageID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[GoldenImage]
	if err := s.client.Do(ctx, http.MethodGet, "/golden-images/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GoldenImagesService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/golden-images", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *GoldenImagesService) Deploy(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "imageID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/golden-images/"+seg+"/deploy", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *GoldenImagesService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[GoldenImage], error) {
	seg, err := EncodeSegment(id, "imageID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[GoldenImage]
	if err := s.client.Do(ctx, http.MethodPatch, "/golden-images/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *GoldenImagesService) Delete(ctx context.Context, id any, opts *RequestOptions) error {
	seg, err := EncodeSegment(id, "imageID")
	if err != nil {
		return err
	}
	return s.client.Do(ctx, http.MethodDelete, "/golden-images/"+seg, nil, nil, nil, opts, true)
}

// FloatingIPsService manages Floating / Failover IPv4+IPv6 resources.
type FloatingIPsService struct{ client *Client }

func (s *FloatingIPsService) List(ctx context.Context, opts *ListOptions) (*ListResponse[FloatingIP], error) {
	var out ListResponse[FloatingIP]
	if err := s.client.Do(ctx, http.MethodGet, "/floating-ips", paginationQuery(opts), nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *FloatingIPsService) Create(ctx context.Context, body map[string]any, opts *RequestOptions) (*SingleResponse[FloatingIP], error) {
	if body == nil {
		body = map[string]any{}
	}
	var out SingleResponse[FloatingIP]
	if err := s.client.Do(ctx, http.MethodPost, "/floating-ips", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *FloatingIPsService) Get(ctx context.Context, id any) (*SingleResponse[FloatingIP], error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[FloatingIP]
	if err := s.client.Do(ctx, http.MethodGet, "/floating-ips/"+seg, nil, nil, &out, nil, true); err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *FloatingIPsService) Update(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (*SingleResponse[FloatingIP], error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	var out SingleResponse[FloatingIP]
	if err := s.client.Do(ctx, http.MethodPatch, "/floating-ips/"+seg, nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return &out, nil
}

// Delete releases a Floating IP. When the server responds with HTTP 200 (e.g. quarantined),
// the decoded JSON map is returned; on HTTP 204 No Content it returns nil, nil.
func (s *FloatingIPsService) Delete(ctx context.Context, id any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodDelete, "/floating-ips/"+seg, nil, nil, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *FloatingIPsService) Assign(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/floating-ips/"+seg+"/assign", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *FloatingIPsService) Unassign(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/floating-ips/"+seg+"/unassign", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *FloatingIPsService) Renew(ctx context.Context, id any, body map[string]any, opts *RequestOptions) (map[string]any, error) {
	seg, err := EncodeSegment(id, "floatingIPID")
	if err != nil {
		return nil, err
	}
	if body == nil {
		body = map[string]any{}
	}
	var out map[string]any
	if err := s.client.Do(ctx, http.MethodPost, "/floating-ips/"+seg+"/renew", nil, body, &out, opts, true); err != nil {
		return nil, err
	}
	return out, nil
}
