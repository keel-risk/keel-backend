// Package blend reads Blend v2 lending pools straight from Soroban RPC, for the
// Lending Exposure Map (SOW 2, Deliverable 1).
//
// WHAT THIS PACKAGE IS NOT. It never signs and never submits. Every call is a
// simulateTransaction against a public account that holds nothing, which is the
// same read the 4 November 2026 census made (docs/evidences/2026-11-04-blend-v2-pool-census).
// It also computes no methodology: it reports what a pool contract returned, at the
// ledger it returned it. Comparing that against Keel's depth figures is the
// exposure comparison rule, which is Al's decision and does not live here.
//
// THE THREE SENTENCES THIS ZONE ASKS FOR. The decision: build the simulate
// envelope and decode every result with github.com/stellar/go-stellar-sdk/xdr
// and strkey, over a JSON-RPC client of about two hundred lines written here. The
// alternative rejected: a hand written XDR subset in the manner of
// internal/horizon/offerxdr.go. Why it was rejected: that file's own header says
// that if a second XDR need ever appears the trade flips and it should be deleted
// rather than extended, and this is the second need, with a larger surface (strkey
// with its CRC16, a transaction envelope, and ScVal maps, vectors, addresses and
// i128), where a wrong width does not fail loudly. The price is that go.mod gains
// the SDK and the Go directive moves to 1.25, which Dockerfile, ci.yml and
// record.yml were moved to in the same change.
package blend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/stellar/go-stellar-sdk/strkey"
	"github.com/stellar/go-stellar-sdk/xdr"
)

// DefaultRPC is the public mainnet endpoint the census used. It needs no key.
const DefaultRPC = "https://mainnet.sorobanrpc.com"

// publicSource is the source account of every simulated transaction. It is a
// well known public address, no secret for it exists in this repository, and
// simulation does not require it to hold funds or even to exist as a funded
// account in the ledger the way a submitted transaction would.
const publicSource = "GAAZI4TCR3TY5OJHCTJC2A4QSY6CJWJH5IAJTGKIN2ER7LBNVKOCCWN7"

// Client is a minimal Soroban JSON-RPC client. The zero value is not usable;
// build one with NewClient.
type Client struct {
	url    string
	http   *http.Client
	source string
}

// NewClient returns a client for the given endpoint. An empty url means DefaultRPC.
func NewClient(url string) *Client {
	if url == "" {
		url = DefaultRPC
	}
	return &Client{url: url, http: &http.Client{Timeout: 30 * time.Second}, source: publicSource}
}

// WithHTTPClient replaces the transport, which the tests use to point at a fake.
func (c *Client) WithHTTPClient(h *http.Client) *Client {
	c.http = h
	return c
}

type rpcRequest struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      int         `json:"id"`
	Method  string      `json:"method"`
	Params  interface{} `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

func (c *Client) call(ctx context.Context, method string, params, out interface{}) error {
	body, err := json.Marshal(rpcRequest{JSONRPC: "2.0", ID: 1, Method: method, Params: params})
	if err != nil {
		return fmt.Errorf("blend: encoding %s request: %w", method, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("blend: building %s request: %w", method, err)
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("blend: %s: %w", method, err)
	}
	defer func() { _ = res.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return fmt.Errorf("blend: reading %s response: %w", method, err)
	}
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("blend: %s: HTTP %d: %.200s", method, res.StatusCode, raw)
	}
	var env rpcResponse
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("blend: decoding %s response: %w", method, err)
	}
	if env.Error != nil {
		return fmt.Errorf("blend: %s: rpc error %d: %s", method, env.Error.Code, env.Error.Message)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(env.Result, out); err != nil {
		return fmt.Errorf("blend: decoding %s result: %w", method, err)
	}
	return nil
}

// Invocation is what one simulated contract call returned.
type Invocation struct {
	// Value is the contract function's return value.
	Value xdr.ScVal
	// LedgerSeq is the latest ledger the RPC reported with the result. Two calls
	// that report the same value read the same ledger; a reader that needs a
	// consistent set compares them, see Reader.ReadPool.
	LedgerSeq uint32
}

// SimulationError is a contract call the RPC simulated and the contract refused. It
// carries the whole message, which Error() shortens: the part a caller needs to tell
// "the contract has no such function" from "the contract failed" can sit after the
// first two hundred characters, so a caller that must decide reads Message and not
// the string.
type SimulationError struct {
	Contract string
	Fn       string
	Message  string
}

func (e *SimulationError) Error() string {
	return fmt.Sprintf("blend: %s.%s: simulation failed: %.200s", e.Contract, e.Fn, e.Message)
}

type simulateResult struct {
	LatestLedger json.Number `json:"latestLedger"`
	Error        string      `json:"error"`
	Results      []struct {
		XDR string `json:"xdr"`
	} `json:"results"`
}

// Invoke simulates one call to a contract function and decodes the return value.
// It is read only by construction: the envelope is unsigned and is never sent to
// sendTransaction anywhere in this package.
func (c *Client) Invoke(ctx context.Context, contract, fn string, args ...xdr.ScVal) (Invocation, error) {
	id, err := ParseContractID(contract)
	if err != nil {
		return Invocation{}, err
	}
	envelope, err := c.simulationEnvelope(id, fn, args)
	if err != nil {
		return Invocation{}, err
	}
	var sim simulateResult
	if err := c.call(ctx, "simulateTransaction", map[string]interface{}{"transaction": envelope}, &sim); err != nil {
		return Invocation{}, err
	}
	if sim.Error != "" {
		return Invocation{}, &SimulationError{Contract: contract, Fn: fn, Message: sim.Error}
	}
	if len(sim.Results) != 1 {
		return Invocation{}, fmt.Errorf("blend: %s.%s: expected one result, got %d", contract, fn, len(sim.Results))
	}
	var val xdr.ScVal
	if err := xdr.SafeUnmarshalBase64(sim.Results[0].XDR, &val); err != nil {
		return Invocation{}, fmt.Errorf("blend: %s.%s: decoding return value: %w", contract, fn, err)
	}
	ledger, err := strconv.ParseUint(sim.LatestLedger.String(), 10, 32)
	if err != nil {
		return Invocation{}, fmt.Errorf("blend: %s.%s: latestLedger %q: %w", contract, fn, sim.LatestLedger, err)
	}
	return Invocation{Value: val, LedgerSeq: uint32(ledger)}, nil
}

func (c *Client) simulationEnvelope(contract xdr.ContractId, fn string, args []xdr.ScVal) (string, error) {
	raw, err := strkey.Decode(strkey.VersionByteAccountID, c.source)
	if err != nil {
		return "", fmt.Errorf("blend: source account: %w", err)
	}
	var key xdr.Uint256
	copy(key[:], raw)
	source, err := xdr.NewMuxedAccount(xdr.CryptoKeyTypeKeyTypeEd25519, key)
	if err != nil {
		return "", fmt.Errorf("blend: source account: %w", err)
	}
	addr, err := xdr.NewScAddress(xdr.ScAddressTypeScAddressTypeContract, contract)
	if err != nil {
		return "", fmt.Errorf("blend: contract address: %w", err)
	}
	host, err := xdr.NewHostFunction(xdr.HostFunctionTypeHostFunctionTypeInvokeContract, xdr.InvokeContractArgs{
		ContractAddress: addr,
		FunctionName:    xdr.ScSymbol(fn),
		Args:            args,
	})
	if err != nil {
		return "", fmt.Errorf("blend: host function: %w", err)
	}
	body, err := xdr.NewOperationBody(xdr.OperationTypeInvokeHostFunction, xdr.InvokeHostFunctionOp{HostFunction: host})
	if err != nil {
		return "", fmt.Errorf("blend: operation body: %w", err)
	}
	tx := xdr.Transaction{
		SourceAccount: source,
		Fee:           100,
		SeqNum:        1,
		Cond:          xdr.Preconditions{Type: xdr.PreconditionTypePrecondNone},
		Memo:          xdr.Memo{Type: xdr.MemoTypeMemoNone},
		Operations:    []xdr.Operation{{Body: body}},
	}
	env, err := xdr.NewTransactionEnvelope(xdr.EnvelopeTypeEnvelopeTypeTx, xdr.TransactionV1Envelope{Tx: tx})
	if err != nil {
		return "", fmt.Errorf("blend: envelope: %w", err)
	}
	return xdr.MarshalBase64(env)
}
