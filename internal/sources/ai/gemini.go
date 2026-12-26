package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"google.golang.org/genai"

	"bimbelin/internal/platform/config"
	"bimbelin/internal/platform/middleware/requestid"
)

var ErrDitolak = errors.New("ai menolak permintaan")
var ErrTerpotong = errors.New("jawaban ai terpotong karena melebihi batas token")
var ErrJawabanKosong = errors.New("ai tidak mengembalikan teks")
var ErrSibuk = errors.New("layanan ai sedang sibuk")

type Gemini struct {
	client    *genai.Client
	errKlien  error
	model     string
	maxTokens int32
}

func NewGemini(cfg config.AI) *Gemini {
	return newGemini(cfg, genai.HTTPOptions{APIVersion: "v1beta"})
}

func newGemini(cfg config.AI, opsi genai.HTTPOptions) *Gemini {
	opsi.RetryOptions = &genai.HTTPRetryOptions{
		Attempts:        genai.Ptr[int32](3),
		HTTPStatusCodes: []int32{500, 502, 503, 504},
	}
	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:      cfg.APIKey,
		Backend:     genai.BackendGeminiAPI,
		HTTPOptions: opsi,
		HTTPClient:  &http.Client{Transport: catatPanggilan{dasar: http.DefaultTransport}},
	})
	g := &Gemini{client: client, model: cfg.Model, maxTokens: int32(cfg.MaxTokens)}
	if err != nil {
		g.errKlien = errors.New("klien gemini tidak bisa dibuat, cek GEMINI_API_KEY")
	}
	return g
}

type Permintaan struct {
	Instruksi string
	Isi       string
}

type Hasil struct {
	Teks        string
	Model       string
	TokenInput  int32
	TokenOutput int32
}

func (g *Gemini) TulisStream(ctx context.Context, p Permintaan, kirim func(teks string) error) (Hasil, error) {
	if g.errKlien != nil {
		return Hasil{}, g.errKlien
	}

	cfg := &genai.GenerateContentConfig{
		MaxOutputTokens: g.maxTokens,
		ThinkingConfig:  &genai.ThinkingConfig{ThinkingLevel: genai.ThinkingLevelLow},
	}
	if strings.TrimSpace(p.Instruksi) != "" {
		cfg.SystemInstruction = &genai.Content{Parts: []*genai.Part{{Text: p.Instruksi}}}
	}
	isi := []*genai.Content{genai.NewContentFromText(p.Isi, genai.RoleUser)}

	var b strings.Builder
	var alasan genai.FinishReason
	var pakai genai.GenerateContentResponseUsageMetadata
	model := g.model
	for resp, err := range g.client.Models.GenerateContentStream(ctx, g.model, isi, cfg) {
		if err != nil {
			return Hasil{}, petakanError(err)
		}
		if fb := resp.PromptFeedback; fb != nil && fb.BlockReason != "" && fb.BlockReason != genai.BlockedReasonUnspecified {
			return Hasil{}, fmt.Errorf("%w: prompt diblokir (%s)", ErrDitolak, fb.BlockReason)
		}
		if resp.UsageMetadata != nil {
			pakai = *resp.UsageMetadata
		}
		if resp.ModelVersion != "" {
			model = resp.ModelVersion
		}
		if len(resp.Candidates) == 0 || resp.Candidates[0] == nil {
			continue
		}
		c := resp.Candidates[0]
		if c.FinishReason != "" {
			alasan = c.FinishReason
		}
		if c.Content == nil {
			continue
		}
		for _, part := range c.Content.Parts {
			if part == nil || part.Thought || part.Text == "" {
				continue
			}
			b.WriteString(part.Text)
			if err := kirim(part.Text); err != nil {
				return Hasil{}, fmt.Errorf("kirim teks gemini: %w", err)
			}
		}
	}

	slog.InfoContext(ctx, "ai selesai",
		slog.String("model", model),
		slog.String("finish_reason", string(alasan)),
		slog.Int("token_input", int(pakai.PromptTokenCount)),
		slog.Int("token_output", int(pakai.CandidatesTokenCount)),
		slog.Int("token_thinking", int(pakai.ThoughtsTokenCount)),
	)

	switch alasan {
	case genai.FinishReasonMaxTokens:
		return Hasil{}, ErrTerpotong
	case genai.FinishReasonSafety, genai.FinishReasonBlocklist, genai.FinishReasonProhibitedContent, genai.FinishReasonSPII, genai.FinishReasonRecitation:
		return Hasil{}, fmt.Errorf("%w: %s", ErrDitolak, alasan)
	}

	teks := strings.TrimSpace(b.String())
	if teks == "" {
		return Hasil{}, ErrJawabanKosong
	}

	return Hasil{
		Teks:        teks,
		Model:       model,
		TokenInput:  pakai.PromptTokenCount,
		TokenOutput: pakai.CandidatesTokenCount,
	}, nil
}

func petakanError(err error) error {
	var apiErr genai.APIError
	if errors.As(err, &apiErr) && (apiErr.Code == http.StatusTooManyRequests || apiErr.Code >= http.StatusInternalServerError) {
		return fmt.Errorf("%w: %w", ErrSibuk, err)
	}
	return fmt.Errorf("panggil gemini: %w", err)
}

type catatPanggilan struct {
	dasar http.RoundTripper
}

func (c catatPanggilan) RoundTrip(req *http.Request) (*http.Response, error) {
	mulai := time.Now()
	resp, err := c.dasar.RoundTrip(req)
	reqID, _ := req.Context().Value(requestid.IDKey).(string)
	attrs := []slog.Attr{
		slog.String("request_id", reqID),
		slog.Int64("durasi_ms", time.Since(mulai).Milliseconds()),
	}
	if err != nil {
		attrs = append(attrs, slog.String("error", err.Error()))
		slog.LogAttrs(req.Context(), slog.LevelInfo, "panggil gemini", attrs...)
		return resp, err
	}
	attrs = append(attrs, slog.Int("status", resp.StatusCode))
	if resp.StatusCode >= http.StatusBadRequest {
		isi, bacaErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(isi))
		attrs = append(attrs, slog.String("pesan", pesanGemini(isi)))
		if bacaErr != nil {
			attrs = append(attrs, slog.String("error_baca", bacaErr.Error()))
		}
	}
	slog.LogAttrs(req.Context(), slog.LevelInfo, "panggil gemini", attrs...)
	return resp, nil
}

func pesanGemini(isi []byte) string {
	var e struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(isi, &e) == nil && e.Error.Message != "" {
		return e.Error.Status + ": " + e.Error.Message
	}
	teks := []rune(strings.Join(strings.Fields(string(isi)), " "))
	if len(teks) > 300 {
		teks = teks[:300]
	}
	return string(teks)
}
