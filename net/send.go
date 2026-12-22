package net

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/invopop/gobl"
	"github.com/invopop/gobl/dsig"
	"github.com/invopop/gobl/head"
)

// Sign sets env's header from and to fields and signs it with key as from
// for to, the pair a GOBL Net envelope must carry a signature for. Options
// are added to the signature. An envelope without a document, as HeaderOnly
// returns, is signed without being validated.
func Sign(env *gobl.Envelope, key *dsig.PrivateKey, from, to Address, opts ...head.SignOption) error {
	if env == nil || env.Head == nil {
		return fmt.Errorf("%w: envelope has no header", ErrVerifyFailed)
	}
	from, err := ParseAddress(string(from))
	if err != nil {
		return err
	}
	to, err = ParseAddress(string(to))
	if err != nil {
		return err
	}
	env.Head.From, env.Head.To = from.URI(), to.URI()
	opts = append(opts, head.WithIssuer(from.String()), head.WithAudience(to.String()))
	if hasDocument(env) {
		return env.Sign(key, opts...)
	}
	// An envelope sent without its document (README.md §8.3): the
	// signature covers the header.
	sig, err := env.Head.Sign(key, opts...)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrVerifyFailed, err)
	}
	env.Signatures = append(env.Signatures, sig)
	return nil
}

// Send posts env to the inbox of its to address. A 202 response succeeds,
// definitive 4xx responses return ErrInboxRejected, and transient failures
// return ErrUnavailable.
func (c *Client) Send(ctx context.Context, env *gobl.Envelope) error {
	if env == nil || env.Head == nil {
		return fmt.Errorf("%w: envelope is nil or has no header", ErrFetchFailed)
	}
	_, to, err := routing(env)
	if err != nil {
		return err
	}
	body, err := json.Marshal(env)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrFetchFailed, err)
	}
	return c.fetcher.Post(ctx, to.InboxURL(), body)
}
