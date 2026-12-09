package guard

import (
	"bufio"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const releaseDomain = "goguardian-release-checksums-v1\x00"

// VerifyManifest checks named regular assets against a checksum manifest. It
// rejects traversal, symlinks, duplicate names and empty manifests.
func VerifyManifest(dir string, raw []byte) error {
	scanner := bufio.NewScanner(strings.NewReader(string(raw)))
	seen := map[string]bool{}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 || !regexp.MustCompile(`^[0-9a-f]{64}$`).MatchString(f[0]) || !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`).MatchString(f[1]) || f[1] == "SHA256SUMS" || seen[f[1]] {
			return fmt.Errorf("invalid manifest entry %q", line)
		}
		seen[f[1]] = true
		p := filepath.Join(dir, f[1])
		st, e := os.Lstat(p)
		if e != nil || !st.Mode().IsRegular() {
			return fmt.Errorf("asset missing or not regular: %s", f[1])
		}
		file, e := os.Open(p)
		if e != nil {
			return e
		}
		h := sha256.New()
		_, e = io.Copy(h, file)
		closeErr := file.Close()
		if e != nil {
			return e
		}
		if closeErr != nil {
			return closeErr
		}
		if hex.EncodeToString(h.Sum(nil)) != f[0] {
			return fmt.Errorf("checksum mismatch: %s", f[1])
		}
	}
	if e := scanner.Err(); e != nil {
		return e
	}
	if len(seen) == 0 {
		return fmt.Errorf("empty checksum manifest")
	}
	return nil
}
func SignRelease(dir string, raw []byte, private string) (string, error) {
	if e := VerifyManifest(dir, raw); e != nil {
		return "", e
	}
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(private))
	if e != nil || len(key) != ed25519.PrivateKeySize {
		return "", fmt.Errorf("invalid signing key")
	}
	return base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.PrivateKey(key), append([]byte(releaseDomain), raw...))), nil
}
func VerifyRelease(dir string, raw []byte, public, signature string) error {
	key, e := base64.StdEncoding.DecodeString(strings.TrimSpace(public))
	sig, err := base64.StdEncoding.DecodeString(strings.TrimSpace(signature))
	if e != nil || err != nil || len(key) != ed25519.PublicKeySize || !ed25519.Verify(ed25519.PublicKey(key), append([]byte(releaseDomain), raw...), sig) {
		return fmt.Errorf("invalid release signature")
	}
	return VerifyManifest(dir, raw)
}
