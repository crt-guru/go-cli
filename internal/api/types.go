package api

// WhoAmI is the response from GET /cli/whoami.
type WhoAmI struct {
	UserID   string   `json:"user_id"`
	TeamID   string   `json:"team_id"`
	TeamName string   `json:"team_name"`
	TeamRole string   `json:"team_role"`
	KeyID    string   `json:"key_id"`
	Scopes   []string `json:"scopes"`
	Plan     PlanInfo `json:"plan"`
}

type PlanInfo struct {
	AssetsLimit        int `json:"assets_limit"`
	AdhocScansPerHour  int `json:"adhoc_scans_per_hour"`
}

// Asset represents a monitored asset.
type Asset struct {
	ID           string `json:"id"`
	Hostname     string `json:"hostname"`
	Port         int    `json:"port"`
	Protocol     string `json:"protocol"`
	Label        string `json:"label,omitempty"`
	Tags         string `json:"tags,omitempty"`
	ServiceType  string `json:"service_type,omitempty"`
	ProjectID    string `json:"project_id,omitempty"`
	Grade        string `json:"grade,omitempty"`
	CertNotAfter string `json:"cert_not_after,omitempty"`
	LastScanAt   string `json:"last_scan_at,omitempty"`
	CreatedAt    string `json:"created_at,omitempty"`
}

type AssetsResponse struct {
	Assets []Asset `json:"assets"`
	Total  int     `json:"total"`
}

type CreateAssetRequest struct {
	Hostname  string `json:"hostname"`
	Port      int    `json:"port,omitempty"`
	Protocol  string `json:"protocol,omitempty"`
	Label     string `json:"label,omitempty"`
	ProjectID string `json:"project_id,omitempty"`
}

type CreateAssetResponse struct {
	ID       string `json:"id"`
	Hostname string `json:"hostname"`
	Port     int    `json:"port"`
	Protocol string `json:"protocol"`
	Label    string `json:"label,omitempty"`
}

type ScanAssetRequest struct {
	Region string `json:"region,omitempty"`
}

type ScanResponse struct {
	ScanJobID string `json:"scan_job_id"`
	Domain    string `json:"domain,omitempty"`
	Port      int    `json:"port,omitempty"`
	Status    string `json:"status"`
}

type AdHocScanRequest struct {
	Domain string `json:"domain"`
	Port   int    `json:"port,omitempty"`
	Region string `json:"region,omitempty"`
}

type ScanStatus struct {
	ScanJobID    string      `json:"scan_job_id"`
	Status       string      `json:"status"`
	Trigger      string      `json:"trigger,omitempty"`
	StartedAt    string      `json:"started_at,omitempty"`
	CompletedAt  string      `json:"completed_at,omitempty"`
	ErrorMessage string      `json:"error_message,omitempty"`
	Result       *ScanResult `json:"result,omitempty"`
	URL          string      `json:"url,omitempty"`
}

type ScanResult struct {
	Grade           string `json:"grade"`
	TLSVersions     string `json:"tls_versions,omitempty"`
	Issuer          string `json:"issuer,omitempty"`
	CertNotBefore   string `json:"cert_not_before,omitempty"`
	CertNotAfter    string `json:"cert_not_after,omitempty"`
	CertFingerprint string `json:"cert_fingerprint,omitempty"`
	Compliance      any    `json:"compliance,omitempty"`
	IssuesCritical  int    `json:"issues_critical"`
	IssuesHigh      int    `json:"issues_high"`
}

type Region struct {
	ID               string `json:"id"`
	RegionCode       string `json:"region_code"`
	Label            string `json:"label"`
	Status           string `json:"status"`
	IsDefault        bool   `json:"is_default"`
	LastHealthCheck  string `json:"last_health_check,omitempty"`
	LastHealthStatus string `json:"last_health_status,omitempty"`
}

type RegionsResponse struct {
	Regions []Region `json:"regions"`
}

// ErrorResponse is returned by the API on errors.
type ErrorResponse struct {
	Error      string `json:"error"`
	Message    string `json:"message,omitempty"`
	Used       int    `json:"used,omitempty"`
	Limit      int    `json:"limit,omitempty"`
	UpgradeURL string `json:"upgrade_url,omitempty"`
}
