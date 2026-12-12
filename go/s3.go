package laneshift

// S3 for the storage disks: AWS Signature V4 (header signing and query presign) and the handful of S3
// REST calls Flysystem's AwsS3V3Adapter makes (PutObject, GetObject, HeadObject, DeleteObject,
// ListObjectsV2, multipart upload). Standard library only; presigned URLs are byte-identical to the
// ones aws/aws-sdk-php produces for Laravel's temporaryUrl() (see testdata/round3/gen_aws_pusher.php).

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

type s3Client struct {
	cfg DiskConfig
	st  *Storage
}

func newS3(cfg DiskConfig, st *Storage) *s3Client { return &s3Client{cfg: cfg, st: st} }

var dnsBucket = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`)

// uriEncode is RFC 3986 percent-encoding as SigV4 and the AWS SDK use it: only A-Za-z0-9-_.~ stay
// literal (and "/" when keepSlash).
func uriEncode(s string, keepSlash bool) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == '~' || (keepSlash && c == '/') {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func (c *s3Client) prefixKey(key string) string {
	root := strings.Trim(c.cfg.Root, "/")
	if root == "" {
		return key
	}
	if key == "" {
		return root
	}
	return root + "/" + key
}

// target resolves scheme, host (with a non-default port) and the URL path for a bucket-relative key.
func (c *s3Client) target(key string) (scheme, host, p string) {
	scheme, host = "https", ""
	if c.cfg.Endpoint != "" {
		u, err := url.Parse(c.cfg.Endpoint)
		if err == nil && u.Host != "" {
			scheme, host = u.Scheme, u.Host
		}
	}
	vhost := !c.cfg.UsePathStyleEndpoint && dnsBucket.MatchString(c.cfg.Bucket)
	if c.cfg.Endpoint == "" {
		// The SDK's legacy global endpoint for us-east-1, regional otherwise.
		base := "s3." + c.cfg.Region + ".amazonaws.com"
		if c.cfg.Region == "us-east-1" {
			base = "s3.amazonaws.com"
		}
		host = base
	}
	if vhost {
		host = c.cfg.Bucket + "." + host
		return scheme, host, "/" + uriEncode(key, true)
	}
	p = "/" + uriEncode(c.cfg.Bucket, false)
	if key != "" {
		p += "/" + uriEncode(key, true)
	}
	return scheme, host, p
}

// objectURL is Storage::url(): the plain object URL (Laravel returns it unsigned).
func (c *s3Client) objectURL(key string) string {
	if c.cfg.URL != "" {
		return strings.TrimRight(c.cfg.URL, "/") + "/" + c.prefixKey(key)
	}
	scheme, host, p := c.target(c.prefixKey(key))
	return scheme + "://" + host + p
}

func hmacBytes(key []byte, data string) []byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(data))
	return m.Sum(nil)
}

func (c *s3Client) signingKey(date string) []byte {
	k := hmacBytes([]byte("AWS4"+c.cfg.Secret), date)
	k = hmacBytes(k, c.cfg.Region)
	k = hmacBytes(k, "s3")
	return hmacBytes(k, "aws4_request")
}

type s3kv struct{ k, v string }

func canonicalQuery(q []s3kv) string {
	enc := make([]s3kv, len(q))
	for i, p := range q {
		enc[i] = s3kv{uriEncode(p.k, false), uriEncode(p.v, false)}
	}
	sort.Slice(enc, func(i, j int) bool {
		if enc[i].k != enc[j].k {
			return enc[i].k < enc[j].k
		}
		return enc[i].v < enc[j].v
	})
	parts := make([]string, len(enc))
	for i, p := range enc {
		parts[i] = p.k + "=" + p.v
	}
	return strings.Join(parts, "&")
}

// presign builds a SigV4 query-string presigned URL for method on key (already prefixed).
func (c *s3Client) presign(method, key string, now time.Time, ttl time.Duration) (string, error) {
	secs := int64(ttl / time.Second)
	if secs <= 0 {
		return "", errors.New("laneshift: temporary URL expiry is in the past")
	}
	if secs > 604800 {
		return "", errors.New("laneshift: S3 presigned URLs are valid for at most 7 days")
	}
	scheme, host, p := c.target(key)
	t := now.UTC()
	amzDate := t.Format("20060102T150405Z")
	date := t.Format("20060102")
	scope := date + "/" + c.cfg.Region + "/s3/aws4_request"
	// The SDK emits the parameters in this order; the signature covers them sorted.
	q := []s3kv{
		{"X-Amz-Content-Sha256", "UNSIGNED-PAYLOAD"},
		{"X-Amz-Algorithm", "AWS4-HMAC-SHA256"},
		{"X-Amz-Credential", c.cfg.Key + "/" + scope},
		{"X-Amz-Date", amzDate},
		{"X-Amz-SignedHeaders", "host"},
		{"X-Amz-Expires", strconv.FormatInt(secs, 10)},
	}
	canon := strings.Join([]string{method, p, canonicalQuery(q), "host:" + host + "\n", "host", "UNSIGNED-PAYLOAD"}, "\n")
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex(canon)
	sig := hex.EncodeToString(hmacBytes(c.signingKey(date), sts))
	var b strings.Builder
	for _, e := range q {
		b.WriteString(uriEncode(e.k, false) + "=" + uriEncode(e.v, false) + "&")
	}
	return scheme + "://" + host + p + "?" + b.String() + "X-Amz-Signature=" + sig, nil
}

func (c *s3Client) presignGet(p string, now time.Time, ttl time.Duration) (string, error) {
	return c.presign("GET", c.prefixKey(p), now, ttl)
}

// sign adds Authorization (and x-amz-date, x-amz-content-sha256) to req, signing host, content-type,
// and every x-amz-* header like the SDK does.
func (c *s3Client) sign(req *http.Request, body []byte, now time.Time) {
	t := now.UTC()
	amzDate := t.Format("20060102T150405Z")
	date := t.Format("20060102")
	payload := sha256Hex(string(body))
	req.Header.Set("x-amz-content-sha256", payload)
	req.Header.Set("x-amz-date", amzDate)
	hdrs := map[string]string{"host": req.URL.Host}
	for k, v := range req.Header {
		lk := strings.ToLower(k)
		if lk == "content-type" || lk == "content-md5" || strings.HasPrefix(lk, "x-amz-") {
			hdrs[lk] = strings.TrimSpace(v[0])
		}
	}
	names := make([]string, 0, len(hdrs))
	for k := range hdrs {
		names = append(names, k)
	}
	sort.Strings(names)
	var ch strings.Builder
	for _, k := range names {
		ch.WriteString(k + ":" + hdrs[k] + "\n")
	}
	var q []s3kv
	for _, part := range strings.Split(req.URL.RawQuery, "&") {
		if part == "" {
			continue
		}
		k, v, _ := strings.Cut(part, "=")
		k, _ = url.QueryUnescape(k)
		v, _ = url.QueryUnescape(v)
		q = append(q, s3kv{k, v})
	}
	signed := strings.Join(names, ";")
	canon := strings.Join([]string{req.Method, req.URL.EscapedPath(), canonicalQuery(q), ch.String(), signed, payload}, "\n")
	scope := date + "/" + c.cfg.Region + "/s3/aws4_request"
	sts := "AWS4-HMAC-SHA256\n" + amzDate + "\n" + scope + "\n" + sha256Hex(canon)
	sig := hex.EncodeToString(hmacBytes(c.signingKey(date), sts))
	req.Header.Set("Authorization", fmt.Sprintf("AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s", c.cfg.Key, scope, signed, sig))
}

type s3Error struct {
	Status int
	Code   string
	Msg    string
}

func (e *s3Error) Error() string { return fmt.Sprintf("s3: %d %s: %s", e.Status, e.Code, e.Msg) }

// do performs a signed request; key is the root-prefixed object key ("" for bucket-level calls).
func (c *s3Client) do(ctx context.Context, method, key string, query []s3kv, hdr map[string]string, body []byte) (*http.Response, []byte, error) {
	scheme, host, p := c.target(key)
	u := scheme + "://" + host + p
	if len(query) > 0 {
		u += "?" + canonicalQuery(query)
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	c.sign(req, body, c.st.Now())
	resp, err := c.st.HTTP.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, nil, err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Code    string `xml:"Code"`
			Message string `xml:"Message"`
		}
		xml.Unmarshal(data, &e)
		if resp.StatusCode == 404 {
			return resp, data, ErrNotFound
		}
		return resp, data, &s3Error{resp.StatusCode, e.Code, e.Message}
	}
	return resp, data, nil
}

const (
	defaultMultipartThreshold = 16 << 20
	defaultPartSize           = 8 << 20
)

func (c *s3Client) put(ctx context.Context, p string, data []byte, o *PutOptions) error {
	ct := o.ContentType
	if ct == "" {
		ct = mime.TypeByExtension(path.Ext(p))
	}
	if ct == "" {
		ct = "application/octet-stream"
	}
	hdr := map[string]string{"Content-Type": ct}
	vis := o.Visibility
	if vis == "" {
		vis = c.cfg.Visibility
	}
	if vis == "public" {
		hdr["x-amz-acl"] = "public-read"
	}
	thr := o.MultipartThreshold
	if thr == 0 {
		thr = defaultMultipartThreshold
	}
	if thr > 0 && int64(len(data)) >= thr {
		return c.putMultipart(ctx, c.prefixKey(p), data, hdr, o.PartSize)
	}
	_, _, err := c.do(ctx, "PUT", c.prefixKey(p), nil, hdr, data)
	return err
}

// putMultipart is CreateMultipartUpload + UploadPart* + CompleteMultipartUpload (abort on failure).
func (c *s3Client) putMultipart(ctx context.Context, key string, data []byte, hdr map[string]string, partSize int64) error {
	if partSize <= 0 {
		partSize = defaultPartSize
	}
	if partSize < 5<<20 {
		partSize = 5 << 20 // S3 minimum for every part but the last
	}
	_, out, err := c.do(ctx, "POST", key, []s3kv{{"uploads", ""}}, hdr, nil)
	if err != nil {
		return err
	}
	var init struct {
		UploadID string `xml:"UploadId"`
	}
	if err := xml.Unmarshal(out, &init); err != nil || init.UploadID == "" {
		return fmt.Errorf("s3: bad CreateMultipartUpload response: %v", err)
	}
	abort := func() { c.do(context.WithoutCancel(ctx), "DELETE", key, []s3kv{{"uploadId", init.UploadID}}, nil, nil) }
	type part struct {
		N    int
		ETag string
	}
	var parts []part
	for off, n := int64(0), 1; off < int64(len(data)); off, n = off+partSize, n+1 {
		end := min(off+partSize, int64(len(data)))
		resp, _, err := c.do(ctx, "PUT", key, []s3kv{{"partNumber", strconv.Itoa(n)}, {"uploadId", init.UploadID}}, nil, data[off:end])
		if err != nil {
			abort()
			return err
		}
		parts = append(parts, part{n, resp.Header.Get("ETag")})
	}
	var x bytes.Buffer
	x.WriteString("<CompleteMultipartUpload>")
	for _, p := range parts {
		fmt.Fprintf(&x, "<Part><PartNumber>%d</PartNumber><ETag>%s</ETag></Part>", p.N, xmlEscape(p.ETag))
	}
	x.WriteString("</CompleteMultipartUpload>")
	_, out, err = c.do(ctx, "POST", key, []s3kv{{"uploadId", init.UploadID}}, map[string]string{"Content-Type": "application/xml"}, x.Bytes())
	if err != nil {
		abort()
		return err
	}
	// S3 may answer 200 with an <Error> body.
	if bytes.Contains(out, []byte("<Error>")) {
		abort()
		return fmt.Errorf("s3: CompleteMultipartUpload failed: %s", out)
	}
	return nil
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	xml.EscapeText(&b, []byte(s))
	return b.String()
}

func (c *s3Client) get(ctx context.Context, p string) ([]byte, error) {
	_, data, err := c.do(ctx, "GET", c.prefixKey(p), nil, nil, nil)
	return data, err
}

func (c *s3Client) size(ctx context.Context, p string) (int64, error) {
	resp, _, err := c.do(ctx, "HEAD", c.prefixKey(p), nil, nil, nil)
	if err != nil {
		return 0, err
	}
	return resp.ContentLength, nil
}

func (c *s3Client) delete(ctx context.Context, p string) error {
	_, _, err := c.do(ctx, "DELETE", c.prefixKey(p), nil, nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (c *s3Client) list(ctx context.Context, dir string) ([]string, error) {
	prefix := c.prefixKey(dir)
	if prefix != "" {
		prefix += "/"
	}
	root := strings.Trim(c.cfg.Root, "/")
	out := []string{}
	token := ""
	for {
		q := []s3kv{{"list-type", "2"}, {"prefix", prefix}, {"delimiter", "/"}}
		if token != "" {
			q = append(q, s3kv{"continuation-token", token})
		}
		_, data, err := c.do(ctx, "GET", "", q, nil, nil)
		if err != nil {
			return nil, err
		}
		var r struct {
			Contents []struct {
				Key string `xml:"Key"`
			} `xml:"Contents"`
			Truncated bool   `xml:"IsTruncated"`
			Next      string `xml:"NextContinuationToken"`
		}
		if err := xml.Unmarshal(data, &r); err != nil {
			return nil, err
		}
		for _, o := range r.Contents {
			k := o.Key
			if strings.HasSuffix(k, "/") {
				continue // directory placeholder
			}
			if root != "" {
				k = strings.TrimPrefix(k, root+"/")
			}
			out = append(out, k)
		}
		if !r.Truncated || r.Next == "" {
			break
		}
		token = r.Next
	}
	sort.Strings(out)
	return out, nil
}
