//go:build integration

package auth_test

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/mailer"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

type captureMailer struct {
	mu       sync.Mutex
	attempts []mailer.Message
	sent     []mailer.Message
	failNext bool
}

func (c *captureMailer) Send(ctx context.Context, msg mailer.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.attempts = append(c.attempts, msg)
	if c.failNext {
		c.failNext = false
		return errors.New("smtp tạm thời lỗi")
	}
	c.sent = append(c.sent, msg)
	return nil
}

func (c *captureMailer) sentMessages() []mailer.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]mailer.Message(nil), c.sent...)
}

func (c *captureMailer) attemptedMessages() []mailer.Message {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]mailer.Message(nil), c.attempts...)
}

var emailTestAuthSecret = []byte("sutraapp-auth-email-test-secret-32bytes!!")

type emailEnv struct {
	db      *database.DB
	ctx     context.Context
	cancel  context.CancelFunc
	queue   *outbox.Queue
	svc     *auth.AuthService
	handler *auth.EmailHandler
	mail    *captureMailer
	now     time.Time
}

func newEmailEnv(t *testing.T) *emailEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	env := &emailEnv{db: db, ctx: ctx, cancel: cancel, now: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC), mail: &captureMailer{}}
	clock := func() time.Time { return env.now }
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret:   emailTestAuthSecret,
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Now:      clock,
	})
	if err != nil {
		cancel()
		t.Fatalf("NewTokenIssuer lỗi: %v", err)
	}
	env.queue = outbox.NewQueue(db, outbox.WithClock(clock))
	if err := env.queue.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	env.svc = auth.NewAuthService(db, issuer, env.queue,
		auth.WithAuthClock(clock),
		auth.WithRefreshTTL(30*24*time.Hour),
		auth.WithRefreshGrace(15*time.Second),
	)
	if err := env.svc.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes auth lỗi: %v", err)
	}
	env.handler = auth.NewEmailHandler(db, env.queue, env.mail, "https://app.test", auth.WithEmailClock(clock))
	t.Cleanup(cancel)
	return env
}

func (e *emailEnv) advance(d time.Duration) {
	e.now = e.now.Add(d)
}

var (
	verifyLinkPattern = regexp.MustCompile(`https://app\.test/xac-minh-email\?token=([A-Za-z0-9_-]+)`)
	resetLinkPattern  = regexp.MustCompile(`https://app\.test/dat-lai-mat-khau\?token=([A-Za-z0-9_%-]+)`)
)

func tokenFromMessage(t *testing.T, msg mailer.Message, pattern *regexp.Regexp) string {
	t.Helper()
	m := pattern.FindStringSubmatch(msg.Text)
	if len(m) != 2 {
		t.Fatalf("không tìm thấy token trong text email: %q", msg.Text)
	}
	raw, err := url.QueryUnescape(m[1])
	if err != nil {
		return m[1]
	}
	return raw
}

func assertRawTokenNotStored(t *testing.T, ctx context.Context, db *database.DB, rawTokens ...string) {
	t.Helper()
	for _, coll := range []string{auth.CollectionNguoiDung, auth.CollectionPhien, auth.CollectionTokenXacThuc, outbox.CollectionName} {
		cur, err := db.Collection(coll).Find(ctx, bson.M{})
		if err != nil {
			t.Fatalf("quét collection %s lỗi: %v", coll, err)
		}
		for cur.Next(ctx) {
			var doc bson.M
			if err := cur.Decode(&doc); err != nil {
				cur.Close(ctx)
				t.Fatalf("decode %s lỗi: %v", coll, err)
			}
			raw, err := bson.MarshalExtJSON(doc, false, false)
			if err != nil {
				cur.Close(ctx)
				t.Fatalf("marshal %s lỗi: %v", coll, err)
			}
			for _, tok := range rawTokens {
				if tok != "" && strings.Contains(string(raw), tok) {
					cur.Close(ctx)
					t.Fatalf("raw token %q bị lưu trong collection %s: %s", tok, coll, string(raw))
				}
			}
		}
		cur.Close(ctx)
	}
}

func tokenDocsFor(t *testing.T, ctx context.Context, db *database.DB, userID bson.ObjectID) []auth.TokenXacThuc {
	t.Helper()
	cur, err := db.Collection(auth.CollectionTokenXacThuc).Find(ctx, bson.M{"nguoiDungId": userID})
	if err != nil {
		t.Fatalf("đọc token_xac_thuc lỗi: %v", err)
	}
	defer cur.Close(ctx)
	var docs []auth.TokenXacThuc
	if err := cur.All(ctx, &docs); err != nil {
		t.Fatalf("decode token_xac_thuc lỗi: %v", err)
	}
	return docs
}

func TestEmailOutboxVerifyResendAndRetryInvalidatesOldToken(t *testing.T) {
	env := newEmailEnv(t)

	// 1. Đăng ký chỉ enqueue outbox; worker sinh token lúc gửi và DB chỉ giữ hash.
	res, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "xacminh@example.com", Password: "MatKhau2026", TenHienThi: "Xác Minh"})
	if err != nil {
		t.Fatalf("Register lỗi: %v", err)
	}
	if docs := tokenDocsFor(t, env.ctx, env.db, res.User.ID); len(docs) != 0 {
		t.Fatalf("trước khi worker chạy không được có token_xac_thuc: %+v", docs)
	}
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch lần 1 = (%d,%v), muốn (1,nil)", processed, err)
	}
	sent := env.mail.sentMessages()
	if len(sent) != 1 || len(sent[0].To) != 1 || sent[0].To[0] != "xacminh@example.com" {
		t.Fatalf("email gửi sai: %+v", sent)
	}
	token1 := tokenFromMessage(t, sent[0], verifyLinkPattern)
	docs := tokenDocsFor(t, env.ctx, env.db, res.User.ID)
	if len(docs) != 1 {
		t.Fatalf("token_xac_thuc = %d, muốn 1", len(docs))
	}
	if docs[0].Loai != auth.LoaiTokenXacMinhEmail || docs[0].TokenHash != auth.HashToken(token1) ||
		docs[0].DaDungLuc != nil || !docs[0].HetHan.Equal(env.now.Add(auth.TokenTTLVerifyEmail)) {
		t.Fatalf("token xác minh lưu sai: %+v", docs[0])
	}
	assertRawTokenNotStored(t, env.ctx, env.db, token1)
	if err := env.svc.VerifyEmail(env.ctx, token1); err != nil {
		t.Fatalf("VerifyEmail token từ email lỗi: %v", err)
	}
	// Đã xác minh → resend không enqueue, không gửi thêm.
	if err := env.svc.ResendVerification(env.ctx, res.User.ID); err != nil {
		t.Fatalf("ResendVerification sau xác minh phải nil: %v", err)
	}
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 0 {
		t.Fatalf("ProcessBatch sau xác minh = (%d,%v), muốn (0,nil)", processed, err)
	}

	// 2. Resend trước xác minh: token cũ bị vô hiệu hoá, chỉ hash token mới tồn tại.
	res2, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "gui-lai@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register user 2 lỗi: %v", err)
	}
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch user 2 lần 1 = (%d,%v)", processed, err)
	}
	sent = env.mail.sentMessages()
	tokenA := tokenFromMessage(t, sent[len(sent)-1], verifyLinkPattern)
	if err := env.svc.ResendVerification(env.ctx, res2.User.ID); err != nil {
		t.Fatalf("ResendVerification lỗi: %v", err)
	}
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch resend = (%d,%v)", processed, err)
	}
	sent = env.mail.sentMessages()
	tokenB := tokenFromMessage(t, sent[len(sent)-1], verifyLinkPattern)
	if tokenA == tokenB {
		t.Fatal("resend phải sinh token mới")
	}
	docs2 := tokenDocsFor(t, env.ctx, env.db, res2.User.ID)
	if len(docs2) != 1 || docs2[0].TokenHash != auth.HashToken(tokenB) {
		t.Fatalf("resend phải thay hash cũ bằng token mới: %+v", docs2)
	}
	assertRawTokenNotStored(t, env.ctx, env.db, tokenA, tokenB)
	if err := env.svc.VerifyEmail(env.ctx, tokenA); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token cũ sau resend err = %v, muốn ErrTokenInvalid", err)
	}
	if err := env.svc.VerifyEmail(env.ctx, tokenB); err != nil {
		t.Errorf("token mới sau resend phải dùng được: %v", err)
	}

	// 3. SMTP lỗi tạm: outbox retry; lần gửi lại sinh token mới và vô hiệu hoá token chưa gửi thành công.
	res3, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "smtp-loi@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register user 3 lỗi: %v", err)
	}
	attemptsBefore := len(env.mail.attemptedMessages())
	env.mail.failNext = true
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch lỗi SMTP = (%d,%v), muốn (1,nil)", processed, err)
	}
	attempts := env.mail.attemptedMessages()
	if len(attempts) != attemptsBefore+1 {
		t.Fatalf("số lần thử gửi = %d, muốn %d", len(attempts), attemptsBefore+1)
	}
	tokenFail := tokenFromMessage(t, attempts[len(attempts)-1], verifyLinkPattern)
	docs3 := tokenDocsFor(t, env.ctx, env.db, res3.User.ID)
	if len(docs3) != 1 || docs3[0].TokenHash != auth.HashToken(tokenFail) {
		t.Fatalf("token lần gửi lỗi phải được lưu tạm để retry thay thế: %+v", docs3)
	}
	var rec outbox.Record
	if err := env.db.Collection(outbox.CollectionName).FindOne(env.ctx, bson.M{
		"loai": outbox.LoaiEmail, "duLieu.loaiEmail": "XacMinhEmail", "duLieu.nguoiDungId": res3.User.ID.Hex(),
	}).Decode(&rec); err != nil {
		t.Fatalf("không tìm thấy outbox lỗi SMTP: %v", err)
	}
	if rec.TrangThai != outbox.TrangThaiChoXuLy || rec.SoLanThu != 1 || rec.LoiCuoi == "" {
		t.Fatalf("outbox sau lỗi SMTP sai: %+v", rec)
	}
	env.advance(5 * time.Second)
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch retry = (%d,%v), muốn (1,nil)", processed, err)
	}
	sent = env.mail.sentMessages()
	tokenRetry := tokenFromMessage(t, sent[len(sent)-1], verifyLinkPattern)
	if tokenRetry == tokenFail {
		t.Fatal("retry phải sinh token mới")
	}
	docs3 = tokenDocsFor(t, env.ctx, env.db, res3.User.ID)
	if len(docs3) != 1 || docs3[0].TokenHash != auth.HashToken(tokenRetry) {
		t.Fatalf("retry phải thay hash token cũ: %+v", docs3)
	}
	assertRawTokenNotStored(t, env.ctx, env.db, tokenFail, tokenRetry)
	if err := env.svc.VerifyEmail(env.ctx, tokenFail); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token lần gửi lỗi err = %v, muốn ErrTokenInvalid", err)
	}
	if err := env.svc.VerifyEmail(env.ctx, tokenRetry); err != nil {
		t.Errorf("token retry phải dùng được: %v", err)
	}
	if err := env.db.Collection(outbox.CollectionName).FindOne(env.ctx, bson.M{"_id": rec.ID}).Decode(&rec); err != nil || rec.TrangThai != outbox.TrangThaiXong {
		t.Errorf("outbox sau retry phải Xong: %+v err=%v", rec, err)
	}
}

func TestEmailOutboxForgotResetAndGoogleNotification(t *testing.T) {
	env := newEmailEnv(t)

	// Quên mật khẩu: worker gửi link reset, token hạn 1h, DB chỉ lưu hash; reset thu hồi phiên cũ.
	reg, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "quen@example.com", Password: "MatKhauCu2026", TenHienThi: "Quên"})
	if err != nil {
		t.Fatalf("Register lỗi: %v", err)
	}
	// Xử lý email xác minh đăng ký trước.
	if _, err := env.handler.ProcessBatch(env.ctx); err != nil {
		t.Fatalf("ProcessBatch verify đăng ký lỗi: %v", err)
	}
	if err := env.svc.ForgotPassword(env.ctx, "quen@example.com"); err != nil {
		t.Fatalf("ForgotPassword lỗi: %v", err)
	}
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch forgot = (%d,%v), muốn (1,nil)", processed, err)
	}
	sent := env.mail.sentMessages()
	resetMsg := sent[len(sent)-1]
	if resetMsg.To[0] != "quen@example.com" || !strings.Contains(resetMsg.Text, "/dat-lai-mat-khau?token=") {
		t.Fatalf("email reset sai: %+v", resetMsg)
	}
	resetToken := tokenFromMessage(t, resetMsg, resetLinkPattern)
	docs := tokenDocsFor(t, env.ctx, env.db, reg.User.ID)
	var resetDocs []auth.TokenXacThuc
	for _, d := range docs {
		if d.Loai == auth.LoaiTokenDatLaiMatKhau {
			resetDocs = append(resetDocs, d)
		}
	}
	if len(resetDocs) != 1 || resetDocs[0].TokenHash != auth.HashToken(resetToken) ||
		!resetDocs[0].HetHan.Equal(env.now.Add(auth.TokenTTLResetPassword)) {
		t.Fatalf("token reset lưu sai: %+v", resetDocs)
	}
	assertRawTokenNotStored(t, env.ctx, env.db, resetToken)
	// Reset thành công: phiên đăng ký cũ bị thu hồi, không tự đăng nhập.
	if err := env.svc.ResetPassword(env.ctx, resetToken, "MatKhauMoi2026"); err != nil {
		t.Fatalf("ResetPassword lỗi: %v", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, reg.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("phiên cũ sau reset phải bị thu hồi: %v", err)
	}
	if err := env.svc.ResetPassword(env.ctx, resetToken, "MatKhauKhac2026"); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token reset dùng lại err = %v, muốn ErrTokenInvalid", err)
	}

	// Thông báo liên kết Google: worker gửi email không kèm token.
	reg2, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "google-thong-bao@example.com", Password: "MatKhau2026", TenHienThi: "Thông Báo"})
	if err != nil {
		t.Fatalf("Register user 2 lỗi: %v", err)
	}
	if _, err := env.handler.ProcessBatch(env.ctx); err != nil {
		t.Fatalf("ProcessBatch verify user 2 lỗi: %v", err)
	}
	if _, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-notify-sub", Email: "google-thong-bao@example.com", EmailVerified: true, Name: "Google",
	}); err != nil {
		t.Fatalf("ResolveGoogleUser lỗi: %v", err)
	}
	beforeNotifyTokens := len(tokenDocsFor(t, env.ctx, env.db, reg2.User.ID))
	if processed, err := env.handler.ProcessBatch(env.ctx); err != nil || processed != 1 {
		t.Fatalf("ProcessBatch thông báo Google = (%d,%v), muốn (1,nil)", processed, err)
	}
	sent = env.mail.sentMessages()
	notifyMsg := sent[len(sent)-1]
	if notifyMsg.To[0] != "google-thong-bao@example.com" || !strings.Contains(notifyMsg.Subject, "Google") ||
		!strings.Contains(notifyMsg.Text, "google-thong-bao@example.com") || strings.Contains(notifyMsg.Text, "token=") {
		t.Fatalf("email thông báo Google sai: %+v", notifyMsg)
	}
	afterNotifyTokens := len(tokenDocsFor(t, env.ctx, env.db, reg2.User.ID))
	if afterNotifyTokens != beforeNotifyTokens {
		t.Errorf("thông báo Google không được tạo token mới: before=%d after=%d", beforeNotifyTokens, afterNotifyTokens)
	}
}
