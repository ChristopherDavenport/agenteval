// Package price costs a run. A [Table] maps model names to [Rates] in
// US dollars per million tokens, loaded from an fs.FS so a product
// keeps its prices beside its suites; [Hook] shapes a table for
// export.Options.Cost and agenteval.Runner.Cost, so the report and the
// exported document agree on one number. Prices change and belong with
// the thing that compares runs, not in the wire package or the record.
package price

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/ChristopherDavenport/openresponses"
)

// Rates are one model's prices in US dollars per million tokens: Input
// for uncached prompt tokens, Cached for prompt tokens served from the
// cache, Output for completion tokens. CacheWrite is the rate for
// prompt tokens written to the provider's prompt cache, and
// CacheWriteByTTL the rate for each time the provider keeps a write,
// keyed as the usage keys its split ("5m", "1h"), since Claude bills a
// five-minute write and a one-hour write differently. Zero and absent
// mean the table has no write rate, and writes are priced as Input.
//
// Above holds the prompt-length tiers of a model whose provider charges
// more for a long prompt, in strictly increasing PromptTokens order. A
// call whose prompt is over a tier's PromptTokens is priced entirely at
// that tier's rates, the highest such tier's, which replace these whole;
// a call at or under every tier's PromptTokens is priced at these.
type Rates struct {
	Input           float64            `json:"input"`
	Cached          float64            `json:"cached"`
	Output          float64            `json:"output"`
	CacheWrite      float64            `json:"cache_write,omitempty"`
	CacheWriteByTTL map[string]float64 `json:"cache_write_by_ttl,omitempty"`
	Above           []Tier             `json:"above,omitempty"`
}

// Tier is the rates of a call whose prompt is over PromptTokens tokens,
// as Anthropic prices Claude Haiku 5.5 higher over 100,000: the prompt
// is the call's whole input, cache reads and cache writes included
// (openresponses' input_tokens), and each call is priced on its own.
// The embedded Rates are the tier's in full, with the same fields and
// JSON keys as the base's beside "prompt_tokens"; a tier holds no tiers
// of its own, and [Parse] refuses one with "above".
type Tier struct {
	PromptTokens int `json:"prompt_tokens"`
	Rates
}

// Cost prices a usage under the rates with the formula ATIF defines,
// (prompt - cached) x input + cached x cached + completion x output,
// with the cache writes openresponses docs/extensions.md section 5
// defines taken out of the uncached prompt and priced at the write
// rate, as its Readers rule asks: each TTL's writes at that TTL's rate
// when the usage splits them, else at CacheWrite, else at Input. Usage
// that reports no writes, and a table with no write rate, price as the
// formula alone does.
//
// The usage is one call's: a call whose prompt, u.InputTokens, is over
// a tier in Above is priced at the highest such tier's rates. With
// tiers, Cost is not linear in usage, so a sum of several calls' usage
// prices wrong; price each call alone and add the costs.
func (r Rates) Cost(u openresponses.Usage) float64 {
	return r.at(u.InputTokens).cost(u)
}

// at returns the rates for a call with a prompt of n tokens: those of
// the highest tier n is over, else the base rates.
func (r Rates) at(n int) Rates {
	for i := len(r.Above) - 1; i >= 0; i-- {
		if n > r.Above[i].PromptTokens {
			return r.Above[i].Rates
		}
	}
	return r
}

// cost prices a usage at these rates alone, tiers aside.
func (r Rates) cost(u openresponses.Usage) float64 {
	cached := u.InputTokensDetails.CachedTokens
	written, writeCost := r.writes(u.InputTokensDetails)
	uncached := u.InputTokens - cached - written
	if uncached < 0 {
		uncached = 0
	}
	return (float64(uncached)*r.Input + float64(cached)*r.Cached + writeCost + float64(u.OutputTokens)*r.Output) / 1e6
}

// writes returns the prompt tokens the usage reports written to the
// cache and their price in dollars per million: each TTL of a valid
// split at its own rate, and any writes the split does not cover at
// the flat write rate.
func (r Rates) writes(d openresponses.InputTokensDetails) (int, float64) {
	total, _ := d.CacheWriteTokens()
	split, ok := d.CacheWriteTokensByTTL()
	if !ok {
		return total, float64(total) * r.writeRate("")
	}
	sum, cost := 0, 0.0
	for ttl, n := range split {
		sum += n
		cost += float64(n) * r.writeRate(ttl)
	}
	if rest := total - sum; rest > 0 {
		sum += rest
		cost += float64(rest) * r.writeRate("")
	}
	return sum, cost
}

// writeRate is the rate for a write kept for ttl: the TTL's own, else
// the flat write rate, else the input rate.
func (r Rates) writeRate(ttl string) float64 {
	if v, ok := r.CacheWriteByTTL[ttl]; ok && ttl != "" && v > 0 {
		return v
	}
	if r.CacheWrite > 0 {
		return r.CacheWrite
	}
	return r.Input
}

// Table maps model names to rates. A name may carry a provider prefix,
// "provider/model"; [Table.For] tries the name as given and then the
// part after the first slash, so one table serves a configuration that
// names its model either way.
type Table map[string]Rates

// Load reads a table from a JSON file in fsys: an object of model name
// to {"input", "cached", "output"}, with "cache_write" and
// "cache_write_by_ttl" for a model whose provider bills a write to its
// prompt cache, and "above" for a model priced higher over a prompt
// length, a list of tiers each with "prompt_tokens" and its own rates
// (see [Tier]):
//
//	{
//	  "claude-sonnet-4-5": {"input": 3, "cached": 0.3, "output": 15,
//	    "cache_write": 3.75, "cache_write_by_ttl": {"5m": 3.75, "1h": 6}},
//	  "claude-haiku-5-5": {"input": 0.1, "cached": 0.01, "output": 0.5,
//	    "cache_write_by_ttl": {"5m": 0.125, "1h": 0.2},
//	    "above": [{"prompt_tokens": 100000, "input": 0.5, "cached": 0.05,
//	      "output": 2.5, "cache_write_by_ttl": {"5m": 0.625, "1h": 1}}]}
//	}
func Load(fsys fs.FS, path string) (Table, error) {
	data, err := fs.ReadFile(fsys, path)
	if err != nil {
		return nil, fmt.Errorf("price: read %s: %w", path, err)
	}
	t, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("price: %s: %w", path, err)
	}
	return t, nil
}

// Parse decodes a table from its JSON form. It refuses a negative
// rate, and tiers that are not in strictly increasing order of a
// positive "prompt_tokens" or that hold tiers of their own.
func Parse(data []byte) (Table, error) {
	var t Table
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	if t == nil {
		return nil, fmt.Errorf("price: table is null")
	}
	for name, r := range t {
		if name == "" {
			return nil, fmt.Errorf("price: empty model name")
		}
		if err := r.check(); err != nil {
			return nil, fmt.Errorf("price: %s: %w", name, err)
		}
		last := 0
		for i, tier := range r.Above {
			if tier.PromptTokens <= 0 {
				return nil, fmt.Errorf("price: %s: tier %d: prompt_tokens %d is not positive", name, i, tier.PromptTokens)
			}
			if tier.PromptTokens <= last {
				return nil, fmt.Errorf("price: %s: tier %d: prompt_tokens %d is not above the tier before's %d", name, i, tier.PromptTokens, last)
			}
			last = tier.PromptTokens
			if tier.Above != nil {
				return nil, fmt.Errorf("price: %s: tier %d: a tier holds no tiers (above)", name, i)
			}
			if err := tier.check(); err != nil {
				return nil, fmt.Errorf("price: %s: tier %d: %w", name, i, err)
			}
		}
	}
	return t, nil
}

// check refuses a negative rate, tiers aside.
func (r Rates) check() error {
	if r.Input < 0 || r.Cached < 0 || r.Output < 0 || r.CacheWrite < 0 {
		return fmt.Errorf("negative rate")
	}
	for ttl, v := range r.CacheWriteByTTL {
		if v < 0 {
			return fmt.Errorf("negative cache write rate for %s", ttl)
		}
	}
	return nil
}

// For returns the rates for a model: the name as given, else the name
// after its first slash.
func (t Table) For(model string) (Rates, bool) {
	if r, ok := t[model]; ok {
		return r, true
	}
	if _, rest, ok := strings.Cut(model, "/"); ok && rest != "" {
		if r, ok := t[rest]; ok {
			return r, true
		}
	}
	return Rates{}, false
}

// Cost prices one call. It reports false for a model the table lacks.
// A table with tiers prices by the call's prompt length, so the usage
// must be one call's, not a sum (see [Rates.Cost]).
func (t Table) Cost(model string, u openresponses.Usage) (float64, bool) {
	r, ok := t.For(model)
	if !ok {
		return 0, false
	}
	return r.Cost(u), true
}

// Hook returns the table's Cost as the function export.Options.Cost
// and agenteval.Runner.Cost take, which call it for each usage a
// session records. A hook from a table with tiers is not linear over
// summed usage, so a caller must price each model call on its own;
// usage that already sums several calls, an entry recording more than
// one attempt, is priced as if one call's prompt were their total.
func Hook(t Table) func(model string, usage openresponses.Usage) (float64, bool) {
	return t.Cost
}
