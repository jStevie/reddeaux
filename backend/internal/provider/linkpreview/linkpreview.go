package linkpreview

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/html"
)

type Preview struct {
	Title       string
	Description string
	ImageURL    string
}

type Provider struct {
	client *http.Client
}

func New() *Provider {
	transport := &http.Transport{
		Proxy: nil,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				return nil, err
			}
			addresses, err := net.DefaultResolver.LookupIP(ctx, "ip", host)
			if err != nil {
				return nil, err
			}
			for _, address := range addresses {
				if !publicIP(address) {
					continue
				}
				connection, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, network, net.JoinHostPort(address.String(), port))
				if err == nil {
					return connection, nil
				}
			}
			return nil, errors.New("link target has no public address")
		},
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= 3 {
				return errors.New("too many redirects")
			}
			return validateURL(request.Context(), request.URL)
		},
	}
	return &Provider{client: client}
}

func (p *Provider) Fetch(ctx context.Context, raw string) (Preview, error) {
	target, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || target.Host == "" || (target.Scheme != "http" && target.Scheme != "https") {
		return Preview{}, errors.New("link URL must be an absolute HTTP(S) URL")
	}
	if err := validateURL(ctx, target); err != nil {
		return Preview{}, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return Preview{}, err
	}
	request.Header.Set("User-Agent", "ReddeauxLinkPreview/1.0")
	request.Header.Set("Accept", "text/html,application/xhtml+xml")
	response, err := p.client.Do(request)
	if err != nil {
		return Preview{}, fmt.Errorf("fetch link preview: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return Preview{}, fmt.Errorf("link returned %d", response.StatusCode)
	}
	if contentType := response.Header.Get("Content-Type"); !strings.Contains(contentType, "text/html") {
		return Preview{}, errors.New("link did not return HTML")
	}
	document, err := html.Parse(io.LimitReader(response.Body, 2<<20))
	if err != nil {
		return Preview{}, fmt.Errorf("parse link HTML: %w", err)
	}
	preview := Preview{}
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.ElementNode && node.Data == "meta" {
			attributes := attributes(node)
			key := attributes["property"]
			if key == "" {
				key = attributes["name"]
			}
			switch key {
			case "og:title":
				if preview.Title == "" {
					preview.Title = strings.TrimSpace(attributes["content"])
				}
			case "og:description":
				if preview.Description == "" {
					preview.Description = strings.TrimSpace(attributes["content"])
				}
			case "og:image":
				image, err := response.Request.URL.Parse(strings.TrimSpace(attributes["content"]))
				if err == nil && image.Scheme != "" && validateURL(ctx, image) == nil {
					preview.ImageURL = image.String()
				}
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
	}
	walk(document)
	if len([]rune(preview.Title)) > 300 {
		preview.Title = string([]rune(preview.Title)[:300])
	}
	if len([]rune(preview.Description)) > 1000 {
		preview.Description = string([]rune(preview.Description)[:1000])
	}
	return preview, nil
}

func validateURL(ctx context.Context, target *url.URL) error {
	if target == nil || target.User != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Hostname() == "" {
		return errors.New("invalid link target")
	}
	addresses, err := net.DefaultResolver.LookupIP(ctx, "ip", target.Hostname())
	if err != nil {
		return fmt.Errorf("resolve link target: %w", err)
	}
	for _, address := range addresses {
		if publicIP(address) {
			return nil
		}
	}
	return errors.New("link target is not publicly routable")
}

func publicIP(address net.IP) bool {
	parsed, ok := netip.AddrFromSlice(address)
	if !ok {
		return false
	}
	parsed = parsed.Unmap()
	for _, prefix := range nonPublicPrefixes {
		if prefix.Contains(parsed) {
			return false
		}
	}
	return parsed.IsGlobalUnicast() &&
		!parsed.IsPrivate() &&
		!parsed.IsLoopback() &&
		!parsed.IsLinkLocalUnicast() &&
		!parsed.IsLinkLocalMulticast() &&
		!parsed.IsMulticast()
}

var nonPublicPrefixes = parsePrefixes(
	"0.0.0.0/8",
	"100.64.0.0/10",
	"192.0.0.0/24",
	"192.0.2.0/24",
	"198.18.0.0/15",
	"198.51.100.0/24",
	"203.0.113.0/24",
	"240.0.0.0/4",
	"2001:2::/48",
	"2001:10::/28",
	"2001:20::/28",
	"2001:db8::/32",
	"3fff::/20",
)

func parsePrefixes(values ...string) []netip.Prefix {
	prefixes := make([]netip.Prefix, 0, len(values))
	for _, value := range values {
		prefixes = append(prefixes, netip.MustParsePrefix(value))
	}
	return prefixes
}

func attributes(node *html.Node) map[string]string {
	result := make(map[string]string)
	for _, attribute := range node.Attr {
		result[attribute.Key] = attribute.Val
	}
	return result
}
