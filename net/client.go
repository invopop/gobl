package net

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	stdnet "net"
	"net/http"
	"sync"
	"time"

	"github.com/invopop/gobl/dsig"
)

const (
	defaultTimeout = 10 * time.Second
	maxBodySize    = 1 << 20 // 1MB
)

// Key cache limits. Published keys are immutable per kid, so fetched
// keys are safe to reuse for a short TTL; the size cap stops hostile
// iss/kid values growing the cache without bound.
const (
	defaultKeyCacheTTL = 5 * time.Minute
	maxKeyCacheTTL     = time.Hour
	maxKeyCacheEntries = 1024
)

// Per-attempt timeouts for the SSRF-safe dialer: an address with others
// left to try gets fallbackDialTimeout, the last one dialTimeout.
const (
	dialTimeout         = 5 * time.Second
	fallbackDialTimeout = 2 * time.Second
)

// safeDialContext is the SSRF-resistant dialer used by HTTPFetcher. It rejects
// hosts that resolve to non-public addresses. Tests and local services should
// inject a custom Fetcher.
func safeDialContext(ctx context.Context, network, addr string) (stdnet.Conn, error) {
	host, port, err := stdnet.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	ips, err := stdnet.DefaultResolver.LookupIP(ctx, "ip", host)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return nil, fmt.Errorf("%w: refusing to dial non-public address %s (%s)", ErrFetchFailed, host, ip)
		}
	}
	// Dial the checked addresses rather than the host name, which would
	// resolve again and could return a different, non-public address.
	return dialAddrs(ctx, network, host, ips, port)
}

// dialAddrs connects to the first of ips that accepts on port, giving
// each address but the last fallbackDialTimeout.
func dialAddrs(ctx context.Context, network, host string, ips []stdnet.IP, port string) (stdnet.Conn, error) {
	var lastErr error
	for i, ip := range ips {
		d := &stdnet.Dialer{Timeout: dialTimeout}
		if i < len(ips)-1 {
			d.Timeout = fallbackDialTimeout
		}
		conn, err := d.DialContext(ctx, network, stdnet.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no addresses for %s", host)
	}
	return nil, fmt.Errorf("%w: %w", ErrUnavailable, lastErr)
}

// isPublicIP reports whether ip is globally reachable: not loopback,
// private, link-local, multicast or unspecified, and in none of the IANA
// special-purpose ranges that are not globally reachable, nor in a
// translation range (NAT64, 6to4, Teredo) that can reach them.
func isPublicIP(ip stdnet.IP) bool {
	if ip == nil {
		return false
	}
	switch {
	case ip.IsLoopback(),
		ip.IsPrivate(),
		ip.IsLinkLocalUnicast(),
		ip.IsLinkLocalMulticast(),
		ip.IsInterfaceLocalMulticast(),
		ip.IsUnspecified(),
		ip.IsMulticast():
		return false
	}
	for _, n := range nonPublicNets {
		if n.Contains(ip) {
			return false
		}
	}
	return true
}

// nonPublicNets lists the ranges the net.IP methods miss, from the IANA
// IPv4 and IPv6 special-purpose address registries.
var nonPublicNets = func() []*stdnet.IPNet {
	cidrs := []string{
		"0.0.0.0/8",       // this network (RFC 791)
		"100.64.0.0/10",   // shared address space (RFC 6598)
		"192.0.0.0/24",    // IETF protocol assignments (RFC 6890)
		"192.0.2.0/24",    // documentation, TEST-NET-1 (RFC 5737)
		"192.88.99.0/24",  // 6to4 relay anycast (RFC 7526)
		"198.18.0.0/15",   // benchmarking (RFC 2544)
		"198.51.100.0/24", // documentation, TEST-NET-2 (RFC 5737)
		"203.0.113.0/24",  // documentation, TEST-NET-3 (RFC 5737)
		"240.0.0.0/4",     // reserved, and broadcast (RFC 1112)
		"64:ff9b::/96",    // NAT64 (RFC 6052)
		"64:ff9b:1::/48",  // local-use NAT64 (RFC 8215)
		"100::/64",        // discard-only (RFC 6666)
		"2001::/23",       // IETF protocol assignments, including Teredo (RFC 2928)
		"2001:db8::/32",   // documentation (RFC 3849)
		"2002::/16",       // 6to4 (RFC 3056)
		"3fff::/20",       // documentation (RFC 9637)
		"5f00::/16",       // segment routing SIDs (RFC 9602)
	}
	nets := make([]*stdnet.IPNet, len(cidrs))
	for i, c := range cidrs {
		_, n, err := stdnet.ParseCIDR(c)
		if err != nil {
			panic(err)
		}
		nets[i] = n
	}
	return nets
}()

// Fetcher is the transport used by a Client: Fetch retrieves
// well-known resources and Post delivers envelopes to an inbox, as
// used by Client.Send. Fetch's header carries the request token the
// Client has minted for a /who request; implementations must forward it.
// Implementations that never deliver (verification-only transports, test
// fixtures) may implement Post as a plain error return.
type Fetcher interface {
	Fetch(ctx context.Context, url string, header http.Header) ([]byte, error)
	Post(ctx context.Context, url string, body []byte) error
}

// HTTPFetcher implements Fetcher using net/http.
type HTTPFetcher struct {
	Client *http.Client
}

// NewHTTPFetcher creates an HTTPFetcher with sensible defaults. Its
// transport rejects any dial whose resolved IP is not globally reachable
// (see isPublicIP), to prevent SSRF attacks via a signed `iss` URI, and
// it follows no redirects. There is no public escape hatch for the SSRF
// guard; in-process test fixtures should inject their own Fetcher via
// WithFetcher.
func NewHTTPFetcher() *HTTPFetcher {
	return newHTTPFetcher(false)
}

// newHTTPFetcher is the internal constructor. allowLoopback bypasses
// the SSRF guard so unit tests can talk to httptest servers bound to
// 127.0.0.1. Not exported.
func newHTTPFetcher(allowLoopback bool) *HTTPFetcher {
	transport := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   dialTimeout,
		ExpectContinueTimeout: 1 * time.Second,
	}
	if !allowLoopback {
		transport.DialContext = safeDialContext
	}
	return &HTTPFetcher{
		Client: &http.Client{
			Timeout:   defaultTimeout,
			Transport: transport,
			// Redirects are not followed (README.md §9): one could
			// downgrade a key fetch, a request token or a delivery
			// to plain HTTP.
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

// Fetch retrieves the body from the given URL, forwarding the given
// headers (e.g. an Authorization request token) on the request.
func (f *HTTPFetcher) Fetch(ctx context.Context, url string, header http.Header) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFetchFailed, err)
	}
	copyHeader(req.Header, header)
	req.Header.Set("Accept", "application/json")

	resp, err := f.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", transportErr(err), err)
	}
	defer resp.Body.Close() // nolint:errcheck

	if resp.StatusCode == http.StatusNoContent {
		return nil, fmt.Errorf("%w: %s", ErrNoContent, url)
	}
	if resp.StatusCode == http.StatusAccepted {
		return nil, fmt.Errorf("%w: %s", ErrPending, url)
	}
	if isRedirect(resp.StatusCode) {
		return nil, redirectErr(resp.StatusCode, url)
	}
	if retryable(resp.StatusCode) {
		return nil, fmt.Errorf("%w: HTTP %d from %s", ErrUnavailable, resp.StatusCode, url)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%w: HTTP %d from %s", ErrFetchFailed, resp.StatusCode, url)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodySize))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return body, nil
}

// isRedirect reports whether status is a redirection.
func isRedirect(status int) bool {
	return status >= 300 && status < 400
}

// redirectErr reports a redirect that was not followed: a definitive
// failure.
func redirectErr(status int, url string) error {
	return fmt.Errorf("%w: HTTP %d from %s: redirects are not followed", ErrFetchFailed, status, url)
}

// retryable reports whether a response status signals a transient
// condition worth retrying: 429 or any 5xx.
func retryable(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

// transportErr classifies a round-trip error: the SSRF guard's
// refusal to dial is permanent (ErrFetchFailed); anything else —
// timeouts, resets, DNS failures — is transient (ErrUnavailable).
func transportErr(err error) error {
	if errors.Is(err, ErrFetchFailed) {
		return ErrFetchFailed
	}
	return ErrUnavailable
}

// Post delivers a JSON body to the given URL. A 202 response is success. Any other 4xx —
// except 429 — reports ErrInboxRejected; 429, 5xx, and transport
// failures report the retryable ErrUnavailable; anything else
// reports ErrFetchFailed.
func (f *HTTPFetcher) Post(ctx context.Context, url string, body []byte) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrFetchFailed, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := f.Client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", transportErr(err), err)
	}
	defer resp.Body.Close() // nolint:errcheck

	switch {
	case resp.StatusCode == http.StatusAccepted:
		return nil
	case isRedirect(resp.StatusCode):
		return redirectErr(resp.StatusCode, url)
	case resp.StatusCode >= 400 && resp.StatusCode < 500 &&
		resp.StatusCode != http.StatusTooManyRequests:
		return fmt.Errorf("%w: HTTP %d from %s", ErrInboxRejected, resp.StatusCode, url)
	case retryable(resp.StatusCode):
		return fmt.Errorf("%w: HTTP %d from %s", ErrUnavailable, resp.StatusCode, url)
	default:
		return fmt.Errorf("%w: HTTP %d from %s", ErrFetchFailed, resp.StatusCode, url)
	}
}

// copyHeader merges src into dst without sharing the underlying
// slices.
func copyHeader(dst, src http.Header) {
	for k, vs := range src {
		for _, v := range vs {
			dst.Add(k, v)
		}
	}
}

// Client performs GOBL Net discovery, delivery, and verification.
type Client struct {
	fetcher     Fetcher
	authorities []Address
	attestors   []Address
	identity    *identity

	keyTTL   time.Duration
	keyMu    sync.Mutex
	keyCache map[string]keyCacheEntry
}

// keyCacheEntry pairs a fetched public key with its expiry.
type keyCacheEntry struct {
	key *dsig.PublicKey
	exp time.Time
}

// identity holds the address and signing key a Client uses to mint
// request tokens for outbound who requests.
type identity struct {
	addr Address
	key  *dsig.PrivateKey
}

// ClientOption configures a Client.
type ClientOption func(*Client)

// WithFetcher sets a custom Fetcher implementation.
func WithFetcher(f Fetcher) ClientOption {
	return func(c *Client) {
		c.fetcher = f
	}
}

// WithAuthorities replaces the client's trusted registration authorities.
func WithAuthorities(addrs ...Address) ClientOption {
	return func(c *Client) {
		c.authorities = append([]Address{}, addrs...)
	}
}

// WithAttestors sets attestors the client accepts directly, without an
// authority naming them (README.md §7.2). There are none by default.
func WithAttestors(addrs ...Address) ClientOption {
	return func(c *Client) {
		c.attestors = append([]Address{}, addrs...)
	}
}

// WithKeyCacheTTL overrides how long fetched public keys are reused
// before being fetched again. Zero disables the cache; the default is
// five minutes, and anything over an hour is treated as an hour
// (README.md §9).
func WithKeyCacheTTL(d time.Duration) ClientOption {
	return func(c *Client) {
		c.keyTTL = min(d, maxKeyCacheTTL)
	}
}

// WithSandbox replaces the client's trusted authorities with
// SandboxAuthorities.
// If combined with WithAuthorities, the last option wins.
func WithSandbox() ClientOption {
	return func(c *Client) {
		c.authorities = append([]Address{}, SandboxAuthorities...)
	}
}

// WithIdentity sets the address and key used to authenticate Who
// requests, which require one.
func WithIdentity(addr Address, key *dsig.PrivateKey) ClientOption {
	return func(c *Client) {
		c.identity = &identity{addr: addr, key: key}
	}
}

// authHeader returns the headers for a request to aud, containing a
// freshly minted bearer token from the client's identity.
func (c *Client) authHeader(aud Address) (http.Header, error) {
	h := http.Header{}
	token, err := NewToken(c.identity.key, c.identity.addr, aud, 0)
	if err != nil {
		return nil, err
	}
	h.Set("Authorization", "Bearer "+token)
	return h, nil
}

// NewClient creates a new GOBL Net client.
func NewClient(opts ...ClientOption) *Client {
	c := &Client{
		fetcher:     NewHTTPFetcher(),
		authorities: append([]Address{}, Authorities...),
		keyTTL:      defaultKeyCacheTTL,
		keyCache:    map[string]keyCacheEntry{},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// FetchKey retrieves a single public key (with its optional validity
// window) from the well-known per-key URL derived from the given
// address and kid. The response body is a JWK (RFC 7517) possibly
// augmented with the `valid_from` / `valid_until` extension members
// understood by dsig.PublicKey.
func (c *Client) FetchKey(ctx context.Context, addr Address, kid string) (*dsig.PublicKey, error) {
	// Canonicalize so the per-key URL uses the ASCII form regardless
	// of how the address was written.
	addr, err := ParseAddress(string(addr))
	if err != nil {
		return nil, err
	}
	if !keyIDPattern.MatchString(kid) {
		return nil, fmt.Errorf("%w: invalid kid %q", ErrFetchFailed, kid)
	}
	url := addr.KeyURL(kid)
	if pk := c.cachedKey(url); pk != nil {
		return pk, nil
	}
	// Key endpoints are open: no request token is attached.
	data, err := c.fetcher.Fetch(ctx, url, nil)
	if err != nil {
		return nil, err
	}
	pk := new(dsig.PublicKey)
	if err := json.Unmarshal(data, pk); err != nil {
		return nil, fmt.Errorf("%w: invalid JWK response: %v", ErrFetchFailed, err)
	}
	if pk.ID() != kid {
		return nil, fmt.Errorf("%w: kid mismatch (got %q, want %q)", ErrFetchFailed, pk.ID(), kid)
	}
	c.storeKey(url, pk)
	return pk, nil
}

// FlushKeyCache empties the client's key cache so subsequent
// attestations refetch published keys — observing a key's removal
// from the issuer's endpoint immediately, e.g. after a reported
// compromise, instead of after the cache TTL.
func (c *Client) FlushKeyCache() {
	c.keyMu.Lock()
	defer c.keyMu.Unlock()
	clear(c.keyCache)
}

// cachedKey returns the unexpired cached key for the given URL, or nil.
func (c *Client) cachedKey(url string) *dsig.PublicKey {
	if c.keyTTL <= 0 {
		return nil
	}
	c.keyMu.Lock()
	defer c.keyMu.Unlock()
	e, ok := c.keyCache[url]
	if !ok {
		return nil
	}
	if time.Now().After(e.exp) {
		delete(c.keyCache, url)
		return nil
	}
	return e.key
}

// storeKey caches a verified-shape key for the client's TTL. When the
// cache is full, expired entries are purged first; if it is still full
// an arbitrary entry is evicted so the cache never exceeds its cap.
func (c *Client) storeKey(url string, pk *dsig.PublicKey) {
	if c.keyTTL <= 0 {
		return
	}
	c.keyMu.Lock()
	defer c.keyMu.Unlock()
	now := time.Now()
	if len(c.keyCache) >= maxKeyCacheEntries {
		for k, e := range c.keyCache {
			if now.After(e.exp) {
				delete(c.keyCache, k)
			}
		}
		for k := range c.keyCache {
			if len(c.keyCache) < maxKeyCacheEntries {
				break
			}
			delete(c.keyCache, k)
		}
	}
	c.keyCache[url] = keyCacheEntry{key: pk, exp: now.Add(c.keyTTL)}
}

// FetchPublicKey is an alias for FetchKey.
func (c *Client) FetchPublicKey(ctx context.Context, addr Address, kid string) (*dsig.PublicKey, error) {
	return c.FetchKey(ctx, addr, kid)
}
