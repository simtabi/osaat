package secrets

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

// WriteJSON writes f to w as indented JSON. Used for the unencrypted
// path — the resulting file should still be mode 600 on disk to
// avoid casual disclosure.
func WriteJSON(f *File, w io.Writer) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(f)
}

// WriteEncrypted encrypts the JSON-encoded File to the given age
// recipient(s) and writes the ciphertext to w. Recipients are
// supplied as age public keys: the post-quantum `age1pq1...` form or
// the X25519 `age1...` form (see ParseRecipient).
//
// age refuses to mix the two kinds in one call, so every recipient of
// one file must be the same kind.
//
// Use a recipients-file form by passing one recipient per line —
// each recipient is parsed independently.
func WriteEncrypted(f *File, recipients []string, w io.Writer) error {
	if len(recipients) == 0 {
		return fmt.Errorf("no age recipients provided")
	}

	parsed, err := ParseRecipients(recipients)
	if err != nil {
		return err
	}

	enc, err := age.Encrypt(w, parsed...)
	if err != nil {
		return fmt.Errorf("age encrypt: %w", err)
	}
	if err := WriteJSON(f, enc); err != nil {
		_ = enc.Close()
		return err
	}
	return enc.Close()
}

// ParseRecipients accepts a list of recipient strings (`age1pq1...`
// post-quantum keys or `age1...` X25519 keys, optionally with
// whitespace) and returns the corresponding age.Recipient values.
func ParseRecipients(recipients []string) ([]age.Recipient, error) {
	out := make([]age.Recipient, 0, len(recipients))
	for _, r := range recipients {
		if r == "" {
			continue
		}
		rec, err := ParseRecipient(r)
		if err != nil {
			return nil, fmt.Errorf("parse age recipient %q: %w", r, err)
		}
		out = append(out, rec)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no usable age recipients")
	}
	return out, nil
}

// ParseRecipient parses one age public key. An `age1pq1...` key is a
// post-quantum hybrid recipient; any other `age1...` key is an X25519
// recipient.
//
// X25519 stays accepted on purpose: it is the key every `age-keygen`
// before v1.4 produced, and rejecting it would break every existing
// `--age-recipient` value and every archive made with one. Its parser is
// deprecated in filippo.io/age, so it is called here and nowhere else.
func ParseRecipient(s string) (age.Recipient, error) {
	if strings.HasPrefix(s, "age1pq1") {
		r, err := age.ParseHybridRecipient(s)
		if err != nil {
			return nil, err
		}
		return r, nil
	}
	r, err := age.ParseX25519Recipient(s) //nolint:staticcheck // SA1019: compatibility with existing age1... recipients; see the doc comment
	if err != nil {
		return nil, err
	}
	return r, nil
}
