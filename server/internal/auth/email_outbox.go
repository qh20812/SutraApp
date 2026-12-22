package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/mailer"
	"sutraapp/server/internal/outbox"
)

type EmailOption func(*EmailHandler)

func WithEmailClock(now func() time.Time) EmailOption {
	return func(h *EmailHandler) {
		if now != nil {
			h.now = now
		}
	}
}

// EmailHandler tiêu thụ outbox loai=Email: sinh token lúc gửi, chỉ lưu hash,
// render template tiếng Việt và gửi qua Mailer.
type EmailHandler struct {
	db         *database.DB
	repo       *Repository
	queue      *outbox.Queue
	mailer     mailer.Mailer
	appBaseURL string
	now        func() time.Time
}

func NewEmailHandler(db *database.DB, q *outbox.Queue, m mailer.Mailer, appBaseURL string, opts ...EmailOption) *EmailHandler {
	if q == nil {
		q = outbox.NewQueue(db)
	}
	h := &EmailHandler{
		db:         db,
		repo:       NewRepository(db),
		queue:      q,
		mailer:     m,
		appBaseURL: strings.TrimSpace(appBaseURL),
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(h)
	}
	return h
}

func dataString(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func (h *EmailHandler) ProcessBatch(ctx context.Context) (int, error) {
	worker := outbox.NewWorker(h.queue, h.handle, outbox.WithLoai(outbox.LoaiEmail))
	return worker.ProcessBatch(ctx)
}

func (h *EmailHandler) handle(ctx context.Context, rec outbox.Record) error {
	if h.mailer == nil {
		return fmt.Errorf("email handler: thiếu Mailer")
	}
	loaiEmail := dataString(rec.DuLieu, "loaiEmail")
	userIDHex := dataString(rec.DuLieu, "nguoiDungId")
	userID, err := bson.ObjectIDFromHex(userIDHex)
	if err != nil {
		return fmt.Errorf("email handler: nguoiDungId không hợp lệ %q", userIDHex)
	}
	switch loaiEmail {
	case mailer.AuthEmailXacMinhEmail:
		user, err := h.repo.FindUserByID(ctx, userID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if user.EmailDaXacMinh {
			return nil
		}
		return h.sendTokenEmail(ctx, user, LoaiTokenXacMinhEmail, TokenTTLVerifyEmail,
			mailer.RenderXacMinhEmail, "XacMinhEmail")
	case mailer.AuthEmailDatLaiMatKhau:
		user, err := h.repo.FindUserByID(ctx, userID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		if user.MatKhauHash == "" {
			return nil
		}
		return h.sendTokenEmail(ctx, user, LoaiTokenDatLaiMatKhau, TokenTTLResetPassword,
			mailer.RenderDatLaiMatKhauEmail, "DatLaiMatKhau")
	case mailer.AuthEmailThongBaoLienKetGoogle:
		user, err := h.repo.FindUserByID(ctx, userID)
		if errors.Is(err, ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		msg, err := mailer.RenderThongBaoLienKetGoogleEmail(mailer.AuthEmailData{
			AppBaseURL: h.appBaseURL,
			TenHienThi: user.TenHienThi,
			Email:      user.Email,
		})
		if err != nil {
			return err
		}
		msg.To = []string{user.Email}
		if err := h.mailer.Send(ctx, msg); err != nil {
			return fmt.Errorf("gửi email ThongBaoLienKetGoogle: %w", err)
		}
		return nil
	default:
		return fmt.Errorf("email handler: loaiEmail không hỗ trợ %q", loaiEmail)
	}
}

func (h *EmailHandler) sendTokenEmail(
	ctx context.Context,
	user NguoiDung,
	loaiToken string,
	ttl time.Duration,
	render func(mailer.AuthEmailData) (mailer.Message, error),
	label string,
) error {
	raw, hash, err := GenerateTokenHash()
	if err != nil {
		return err
	}
	now := h.now().UTC()
	tok := TokenXacThuc{
		ID:          bson.NewObjectID(),
		NguoiDungID: user.ID,
		Loai:        loaiToken,
		TokenHash:   hash,
		HetHan:      now.Add(ttl),
		CreatedAt:   now,
	}
	if err := h.repo.ReplaceToken(ctx, tok); err != nil {
		return err
	}
	msg, err := render(mailer.AuthEmailData{
		AppBaseURL: h.appBaseURL,
		Token:      raw,
		TenHienThi: user.TenHienThi,
		Email:      user.Email,
	})
	if err != nil {
		return err
	}
	msg.To = []string{user.Email}
	if err := h.mailer.Send(ctx, msg); err != nil {
		return fmt.Errorf("gửi email %s: %w", label, err)
	}
	return nil
}
