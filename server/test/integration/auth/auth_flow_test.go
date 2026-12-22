//go:build integration

package auth_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/auth"
	"sutraapp/server/internal/database"
	"sutraapp/server/internal/outbox"
	"sutraapp/server/test/testutil"
)

var testAuthSecret = []byte("sutraapp-auth-integration-secret-key-32bytes!")

type authEnv struct {
	db     *database.DB
	ctx    context.Context
	cancel context.CancelFunc
	queue  *outbox.Queue
	issuer *auth.TokenIssuer
	svc    *auth.AuthService
	now    time.Time
}

func newAuthEnv(t *testing.T, grace time.Duration) *authEnv {
	t.Helper()
	db := testutil.NewTestDB(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	env := &authEnv{db: db, ctx: ctx, cancel: cancel, now: time.Date(2026, 12, 22, 9, 0, 0, 0, time.UTC)}
	clock := func() time.Time { return env.now }
	issuer, err := auth.NewTokenIssuer(auth.TokenIssuerConfig{
		Secret:   testAuthSecret,
		Issuer:   "sutraapp",
		Audience: "sutraapp-web",
		TTL:      15 * time.Minute,
		Leeway:   30 * time.Second,
		Now:      clock,
	})
	if err != nil {
		cancel()
		t.Fatalf("NewTokenIssuer lỗi: %v", err)
	}
	env.issuer = issuer
	env.queue = outbox.NewQueue(db, outbox.WithClock(clock))
	if err := env.queue.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes outbox lỗi: %v", err)
	}
	env.svc = auth.NewAuthService(db, issuer, env.queue,
		auth.WithAuthClock(clock),
		auth.WithRefreshTTL(30*24*time.Hour),
		auth.WithRefreshGrace(grace),
	)
	if err := env.svc.EnsureIndexes(ctx); err != nil {
		cancel()
		t.Fatalf("EnsureIndexes auth lỗi: %v", err)
	}
	t.Cleanup(cancel)
	return env
}

func (e *authEnv) advance(d time.Duration) {
	e.now = e.now.Add(d)
}

func indexNamesFor(t *testing.T, ctx context.Context, db *database.DB, coll string) []string {
	t.Helper()
	cur, err := db.Collection(coll).Indexes().List(ctx)
	if err != nil {
		t.Fatalf("list indexes %s lỗi: %v", coll, err)
	}
	defer cur.Close(ctx)
	var names []string
	for cur.Next(ctx) {
		var idx bson.M
		if err := cur.Decode(&idx); err != nil {
			t.Fatalf("decode index %s lỗi: %v", coll, err)
		}
		if n, ok := idx["name"].(string); ok {
			names = append(names, n)
		}
	}
	return names
}

func hasIndex(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func insertTestToken(t *testing.T, ctx context.Context, db *database.DB, userID bson.ObjectID, loai string, expires time.Time) string {
	t.Helper()
	raw, hash, err := auth.GenerateTokenHash()
	if err != nil {
		t.Fatalf("GenerateTokenHash lỗi: %v", err)
	}
	now := time.Now().UTC()
	if _, err := db.Collection(auth.CollectionTokenXacThuc).InsertOne(ctx, auth.TokenXacThuc{
		ID:          bson.NewObjectID(),
		NguoiDungID: userID,
		Loai:        loai,
		TokenHash:   hash,
		HetHan:      expires,
		CreatedAt:   now,
	}); err != nil {
		t.Fatalf("chèn token test lỗi: %v", err)
	}
	return raw
}

func verifyUserForTest(t *testing.T, env *authEnv, userID bson.ObjectID) {
	t.Helper()
	raw := insertTestToken(t, env.ctx, env.db, userID, auth.LoaiTokenXacMinhEmail, env.now.Add(24*time.Hour))
	if err := env.svc.VerifyEmail(env.ctx, raw); err != nil {
		t.Fatalf("VerifyEmail test lỗi: %v", err)
	}
}

func outboxEmailsFor(t *testing.T, ctx context.Context, db *database.DB, userID bson.ObjectID, loaiEmail string) []outbox.Record {
	t.Helper()
	cur, err := db.Collection(outbox.CollectionName).Find(ctx, bson.M{
		"loai":               outbox.LoaiEmail,
		"duLieu.loaiEmail":   loaiEmail,
		"duLieu.nguoiDungId": userID.Hex(),
	})
	if err != nil {
		t.Fatalf("đọc outbox email lỗi: %v", err)
	}
	defer cur.Close(ctx)
	var out []outbox.Record
	if err := cur.All(ctx, &out); err != nil {
		t.Fatalf("decode outbox email lỗi: %v", err)
	}
	return out
}

func assertValidationField(t *testing.T, err error, field string) {
	t.Helper()
	var ve *auth.ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("err = %T %v, muốn ValidationError", err, err)
	}
	for _, f := range ve.Fields {
		if f.Field == field && f.Message != "" {
			return
		}
	}
	t.Fatalf("ValidationError thiếu field %q: %+v", field, ve.Fields)
}

func TestAuthIndexesRegisterVerifyProfileAndLogout(t *testing.T) {
	env := newAuthEnv(t, 15*time.Second)
	if err := env.svc.EnsureIndexes(env.ctx); err != nil {
		t.Fatalf("EnsureIndexes lần 2 phải idempotent: %v", err)
	}
	for coll, wants := range map[string][]string{
		auth.CollectionNguoiDung:    {"email_1", "googleId_1", "vaiTro_1_biKhoa_1"},
		auth.CollectionPhien:        {"tokenHash_1", "nguoiDungId_1_daThuHoi_1", "familyId_1", "hetHan_1"},
		auth.CollectionTokenXacThuc: {"tokenHash_1", "nguoiDungId_1_loai_1", "hetHan_1"},
	} {
		names := indexNamesFor(t, env.ctx, env.db, coll)
		for _, want := range wants {
			if !hasIndex(names, want) {
				t.Errorf("thiếu index %s.%s; có %v", coll, want, names)
			}
		}
	}
	// Index hetHan_1 trên phien là TTL expireAfterSeconds=0.
	cur, err := env.db.Collection(auth.CollectionPhien).Indexes().List(env.ctx)
	if err != nil {
		t.Fatalf("list index phien lỗi: %v", err)
	}
	defer cur.Close(env.ctx)
	foundTTL := false
	for cur.Next(env.ctx) {
		var idx bson.M
		_ = cur.Decode(&idx)
		if idx["name"] == "hetHan_1" {
			foundTTL = true
			v, ok := idx["expireAfterSeconds"]
			if !ok || fmt.Sprint(v) != "0" {
				t.Errorf("expireAfterSeconds = %v, muốn 0; index=%v", v, idx)
			}
		}
	}
	if !foundTTL {
		t.Fatal("không tìm thấy index hetHan_1 trên phien")
	}

	res, err := env.svc.Register(env.ctx, auth.RegisterInput{
		Email: "  NguoiDung@Example.COM ", Password: "MatKhau2026", TenHienThi: " An ",
	})
	if err != nil {
		t.Fatalf("Register lỗi: %v", err)
	}
	view := res.User.View()
	if res.User.ID.IsZero() || view.ID != res.User.ID.Hex() || view.Email != "nguoidung@example.com" ||
		view.VaiTro != auth.VaiTroUser || view.BiKhoa || view.EmailDaXacMinh ||
		!view.CoMatKhau || view.CoGoogle || view.MuiGio != auth.MuiGioMacDinh ||
		view.TenHienThi == nil || *view.TenHienThi != "An" || view.AnhDaiDien != nil {
		t.Fatalf("kết quả Register/View sai: %+v / %+v", res.User, view)
	}
	if res.User.MatKhauHash == "" || res.User.MatKhauHash == "MatKhau2026" || strings.Contains(res.User.MatKhauHash, "MatKhau2026") {
		t.Fatalf("matKhauHash sai: %q", res.User.MatKhauHash)
	}
	if res.SessionID.IsZero() || res.RefreshToken == "" || res.AccessToken == "" || res.FamilyID == "" {
		t.Fatalf("AuthResult thiếu token/session: %+v", res)
	}
	if !res.AccessExpiresAt.Equal(env.now.Add(15*time.Minute)) || !res.RefreshExpiresAt.Equal(env.now.Add(30*24*time.Hour)) {
		t.Errorf("thời hạn token sai: access=%v refresh=%v", res.AccessExpiresAt, res.RefreshExpiresAt)
	}

	// DB chỉ lưu hash refresh token, không lưu raw.
	var phien auth.Phien
	if err := env.db.Collection(auth.CollectionPhien).FindOne(env.ctx, bson.M{"_id": res.SessionID}).Decode(&phien); err != nil {
		t.Fatalf("đọc phien lỗi: %v", err)
	}
	if phien.TokenHash != auth.HashToken(res.RefreshToken) || phien.TokenHash == res.RefreshToken ||
		phien.FamilyID != res.FamilyID || phien.DaThuHoi || !phien.HetHan.Equal(res.RefreshExpiresAt) ||
		phien.NguoiDungID != res.User.ID || phien.TaoLuc.IsZero() {
		t.Fatalf("phien lưu sai: %+v", phien)
	}
	emails := outboxEmailsFor(t, env.ctx, env.db, res.User.ID, "XacMinhEmail")
	if len(emails) != 1 {
		t.Fatalf("outbox XacMinhEmail = %d, muốn 1", len(emails))
	}
	if _, hasToken := emails[0].DuLieu["token"]; hasToken {
		t.Error("outbox không được chứa token thô")
	}
	if emails[0].DuLieu["email"] != "nguoidung@example.com" {
		t.Errorf("outbox email sai: %v", emails[0].DuLieu)
	}

	// Trùng email (khác hoa/thường) → ErrEmailTaken; input sai → ValidationError.
	if _, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "NGUOIDUNG@example.com", Password: "MatKhau2026"}); !errors.Is(err, auth.ErrEmailTaken) {
		t.Errorf("register trùng email err = %v, muốn ErrEmailTaken", err)
	}
	if _, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "khong-phai-email", Password: "MatKhau2026"}); err == nil {
		t.Error("email sai phải lỗi")
	} else {
		assertValidationField(t, err, "email")
	}
	if _, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "a@example.com", Password: "12345678"}); err == nil {
		t.Error("mật khẩu yếu phải lỗi")
	} else {
		assertValidationField(t, err, "password")
	}
	if _, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "b@example.com", Password: "MatKhau2026", TenHienThi: strings.Repeat("a", 81)}); err == nil {
		t.Error("tenHienThi > 80 phải lỗi")
	} else {
		assertValidationField(t, err, "tenHienThi")
	}
	if n, _ := env.db.Collection(auth.CollectionNguoiDung).CountDocuments(env.ctx, bson.M{"email": "nguoidung@example.com"}); n != 1 {
		t.Errorf("số user trùng email = %d, muốn 1", n)
	}

	// Authenticate access token; token rác bị từ chối.
	authUser, authPhien, err := env.svc.Authenticate(env.ctx, res.AccessToken)
	if err != nil || authUser.ID != res.User.ID || authPhien.ID != res.SessionID {
		t.Fatalf("Authenticate = (%+v,%+v,%v)", authUser, authPhien, err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, res.AccessToken+"x"); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("Authenticate token rác err = %v, muốn ErrTokenInvalid", err)
	}

	// Xác minh email bằng token một lần dùng.
	rawVerify := insertTestToken(t, env.ctx, env.db, res.User.ID, auth.LoaiTokenXacMinhEmail, env.now.Add(auth.TokenTTLVerifyEmail))
	if err := env.svc.VerifyEmail(env.ctx, rawVerify); err != nil {
		t.Fatalf("VerifyEmail lỗi: %v", err)
	}
	var userAfter auth.NguoiDung
	if err := env.db.Collection(auth.CollectionNguoiDung).FindOne(env.ctx, bson.M{"_id": res.User.ID}).Decode(&userAfter); err != nil || !userAfter.EmailDaXacMinh {
		t.Fatalf("email chưa được đánh dấu xác minh: %+v err=%v", userAfter, err)
	}
	if err := env.svc.VerifyEmail(env.ctx, rawVerify); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("dùng lại token xác minh err = %v, muốn ErrTokenInvalid", err)
	}
	expiredVerify := insertTestToken(t, env.ctx, env.db, res.User.ID, auth.LoaiTokenXacMinhEmail, env.now.Add(-time.Minute))
	if err := env.svc.VerifyEmail(env.ctx, expiredVerify); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token hết hạn err = %v, muốn ErrTokenInvalid", err)
	}
	wrongPurpose := insertTestToken(t, env.ctx, env.db, res.User.ID, auth.LoaiTokenDatLaiMatKhau, env.now.Add(time.Hour))
	if err := env.svc.VerifyEmail(env.ctx, wrongPurpose); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token sai loại err = %v, muốn ErrTokenInvalid", err)
	}

	// Cập nhật hồ sơ: tên hiển thị + múi giờ; không có email trong input.
	tenMoi := "Nguyễn An"
	muigioMoi := "Asia/Tokyo"
	updated, err := env.svc.UpdateProfile(env.ctx, res.User.ID, auth.ProfileInput{TenHienThi: &tenMoi, MuiGio: &muigioMoi})
	if err != nil {
		t.Fatalf("UpdateProfile lỗi: %v", err)
	}
	updatedView := updated.View()
	if updatedView.TenHienThi == nil || *updatedView.TenHienThi != tenMoi || updatedView.MuiGio != muigioMoi || updatedView.Email != "nguoidung@example.com" {
		t.Fatalf("UpdateProfile kết quả sai: %+v", updatedView)
	}
	badTZ := "Sai/MuiGio"
	if _, err := env.svc.UpdateProfile(env.ctx, res.User.ID, auth.ProfileInput{MuiGio: &badTZ}); err == nil {
		t.Error("múi giờ sai phải lỗi")
	} else {
		assertValidationField(t, err, "muiGio")
	}
	tooLong := strings.Repeat("x", 81)
	if _, err := env.svc.UpdateProfile(env.ctx, res.User.ID, auth.ProfileInput{TenHienThi: &tooLong}); err == nil {
		t.Error("tenHienThi dài phải lỗi")
	} else {
		assertValidationField(t, err, "tenHienThi")
	}
	unchanged, err := env.svc.UpdateProfile(env.ctx, res.User.ID, auth.ProfileInput{})
	if err != nil || unchanged.TenHienThi != tenMoi || unchanged.MuiGio != muigioMoi {
		t.Errorf("UpdateProfile rỗng không được đổi dữ liệu: %+v err=%v", unchanged, err)
	}

	// Đăng xuất thu hồi phiên hiện tại ngay.
	if err := env.svc.Logout(env.ctx, res.SessionID); err != nil {
		t.Fatalf("Logout lỗi: %v", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, res.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("Authenticate sau logout err = %v, muốn ErrTokenInvalid", err)
	}
	if _, err := env.svc.Refresh(env.ctx, res.RefreshToken); !errors.Is(err, auth.ErrRefreshInvalid) {
		t.Errorf("Refresh sau logout err = %v, muốn ErrRefreshInvalid", err)
	}

	// Login lại đúng/sai mật khẩu.
	if _, err := env.svc.Login(env.ctx, "nguoidung@example.com", "SaiMatKhau1"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("login sai mật khẩu err = %v, muốn ErrInvalidCredentials", err)
	}
	if _, err := env.svc.Login(env.ctx, "khongtontai@example.com", "MatKhau2026"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("login email không tồn tại err = %v, muốn ErrInvalidCredentials", err)
	}
	loginRes, err := env.svc.Login(env.ctx, " NGUOIDUNG@example.com ", "MatKhau2026")
	if err != nil {
		t.Fatalf("Login lỗi: %v", err)
	}
	if loginRes.User.ID != res.User.ID || loginRes.SessionID == res.SessionID {
		t.Errorf("Login phải tạo phiên mới cho cùng user: %+v", loginRes)
	}
}

func TestAuthPasswordFlowsResetChangeAndLock(t *testing.T) {
	env := newAuthEnv(t, 15*time.Second)
	userRes, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "matkhau@example.com", Password: "MatKhauCu2026", TenHienThi: "Mật Khẩu"})
	if err != nil {
		t.Fatalf("Register lỗi: %v", err)
	}
	verifyUserForTest(t, env, userRes.User.ID)
	// Tạo phiên thứ hai để kiểm reset/change thu hồi mọi phiên khác.
	session2, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauCu2026")
	if err != nil {
		t.Fatalf("Login phiên 2 lỗi: %v", err)
	}
	beforeSessions, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": userRes.User.ID})

	// Forgot password: email tồn tại hay không đều trả nil; chỉ email có tài khoản mới enqueue outbox.
	if err := env.svc.ForgotPassword(env.ctx, "khong-ton-tai@example.com"); err != nil {
		t.Fatalf("ForgotPassword email không tồn tại phải nil: %v", err)
	}
	if err := env.svc.ForgotPassword(env.ctx, "matkhau@example.com"); err != nil {
		t.Fatalf("ForgotPassword lỗi: %v", err)
	}
	resetEmails := outboxEmailsFor(t, env.ctx, env.db, userRes.User.ID, "DatLaiMatKhau")
	if len(resetEmails) != 1 {
		t.Fatalf("outbox DatLaiMatKhau = %d, muốn 1", len(resetEmails))
	}
	if _, hasToken := resetEmails[0].DuLieu["token"]; hasToken {
		t.Error("outbox reset không được chứa token")
	}
	// Không email nào khác được enqueue cho email không tồn tại.
	if n, _ := env.db.Collection(outbox.CollectionName).CountDocuments(env.ctx, bson.M{"loai": outbox.LoaiEmail, "duLieu.email": "khong-ton-tai@example.com"}); n != 0 {
		t.Errorf("email không tồn tại không được tạo outbox: %d", n)
	}

	rawReset := insertTestToken(t, env.ctx, env.db, userRes.User.ID, auth.LoaiTokenDatLaiMatKhau, env.now.Add(auth.TokenTTLResetPassword))
	if err := env.svc.ResetPassword(env.ctx, rawReset, "abc"); err == nil {
		t.Error("mật khẩu mới yếu phải lỗi")
	} else {
		assertValidationField(t, err, "newPassword")
	}
	// Token chưa bị tiêu thụ bởi lần validate lỗi.
	if err := env.svc.ResetPassword(env.ctx, rawReset, "MatKhauMoi2026"); err != nil {
		t.Fatalf("ResetPassword lỗi: %v", err)
	}
	if err := env.svc.ResetPassword(env.ctx, rawReset, "MatKhauKhac2026"); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("dùng lại token reset err = %v, muốn ErrTokenInvalid", err)
	}
	afterSessions, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": userRes.User.ID})
	if afterSessions != beforeSessions {
		t.Errorf("ResetPassword không được tự tạo phiên: before=%d after=%d", beforeSessions, afterSessions)
	}
	var activeCount int64
	activeCount, _ = env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": userRes.User.ID, "daThuHoi": false})
	if activeCount != 0 {
		t.Errorf("ResetPassword phải thu hồi mọi phiên, còn %d active", activeCount)
	}
	if _, err := env.svc.Refresh(env.ctx, session2.RefreshToken); err == nil {
		t.Error("refresh token cũ sau reset phải bị từ chối")
	}
	if _, _, err := env.svc.Authenticate(env.ctx, session2.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("access token cũ sau reset err = %v, muốn ErrTokenInvalid", err)
	}
	if _, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauCu2026"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("login mật khẩu cũ err = %v, muốn ErrInvalidCredentials", err)
	}
	loginNew, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2026")
	if err != nil {
		t.Fatalf("Login mật khẩu mới lỗi: %v", err)
	}
	expiredReset := insertTestToken(t, env.ctx, env.db, userRes.User.ID, auth.LoaiTokenDatLaiMatKhau, env.now.Add(-time.Minute))
	if err := env.svc.ResetPassword(env.ctx, expiredReset, "MatKhauKhac2026"); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("token reset hết hạn err = %v, muốn ErrTokenInvalid", err)
	}

	// Đổi mật khẩu: sai hiện tại → lỗi; đúng → thu hồi phiên khác, giữ phiên hiện tại.
	sessionOther, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2026")
	if err != nil {
		t.Fatalf("Login phiên khác lỗi: %v", err)
	}
	if err := env.svc.ChangePassword(env.ctx, userRes.User.ID, loginNew.SessionID, "SaiHienTai1", "MatKhauMoi2027"); err == nil {
		t.Error("đổi mật khẩu sai hiện tại phải lỗi")
	} else {
		assertValidationField(t, err, "currentPassword")
	}
	if err := env.svc.ChangePassword(env.ctx, userRes.User.ID, loginNew.SessionID, "MatKhauMoi2026", "MatKhauMoi2027"); err != nil {
		t.Fatalf("ChangePassword lỗi: %v", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, loginNew.AccessToken); err != nil {
		t.Errorf("phiên hiện tại phải còn hiệu lực: %v", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, sessionOther.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("phiên khác phải bị thu hồi: %v", err)
	}
	if _, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2026"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("login mật khẩu trước đổi err = %v, muốn ErrInvalidCredentials", err)
	}
	if _, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2027"); err != nil {
		t.Fatalf("login mật khẩu sau đổi lỗi: %v", err)
	}

	// Tài khoản Google-only không đổi mật khẩu được.
	gOnly, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{Sub: "g-only-pass", Email: "googleonly@example.com", EmailVerified: true, Name: "Google Only"})
	if err != nil {
		t.Fatalf("ResolveGoogleUser lỗi: %v", err)
	}
	if err := env.svc.ChangePassword(env.ctx, gOnly.User.ID, gOnly.SessionID, "x", "MatKhauMoi2027"); !errors.Is(err, auth.ErrNoPassword) {
		t.Errorf("đổi mật khẩu tài khoản Google-only err = %v, muốn ErrNoPassword", err)
	}

	// Khoá tài khoản: chặn login/refresh/request kế tiếp ngay; mở khoá lại dùng được.
	activeLogin, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2027")
	if err != nil {
		t.Fatalf("Login trước khi khoá lỗi: %v", err)
	}
	if _, err := env.db.Collection(auth.CollectionNguoiDung).UpdateOne(env.ctx, bson.M{"_id": userRes.User.ID}, bson.M{"$set": bson.M{"biKhoa": true}}); err != nil {
		t.Fatalf("khoá user lỗi: %v", err)
	}
	if _, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2027"); !errors.Is(err, auth.ErrAccountLocked) {
		t.Errorf("login khi bị khoá err = %v, muốn ErrAccountLocked", err)
	}
	if _, err := env.svc.Refresh(env.ctx, activeLogin.RefreshToken); !errors.Is(err, auth.ErrAccountLocked) {
		t.Errorf("refresh khi bị khoá err = %v, muốn ErrAccountLocked", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, activeLogin.AccessToken); !errors.Is(err, auth.ErrAccountLocked) {
		t.Errorf("request kế tiếp khi bị khoá err = %v, muốn ErrAccountLocked", err)
	}
	if _, err := env.db.Collection(auth.CollectionNguoiDung).UpdateOne(env.ctx, bson.M{"_id": userRes.User.ID}, bson.M{"$set": bson.M{"biKhoa": false}}); err != nil {
		t.Fatalf("mở khoá user lỗi: %v", err)
	}
	if _, err := env.svc.Login(env.ctx, "matkhau@example.com", "MatKhauMoi2027"); err != nil {
		t.Errorf("login sau mở khoá lỗi: %v", err)
	}
}

func TestAuthRefreshRotationGraceReuseAndExpiry(t *testing.T) {
	env := newAuthEnv(t, 15*time.Second)
	res0, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "refresh@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register lỗi: %v", err)
	}
	rt0 := res0.RefreshToken
	env.advance(time.Minute)
	res1, err := env.svc.Refresh(env.ctx, rt0)
	if err != nil {
		t.Fatalf("Refresh lần 1 lỗi: %v", err)
	}
	if res1.RefreshToken == rt0 || res1.SessionID == res0.SessionID || res1.FamilyID != res0.FamilyID {
		t.Fatalf("rotation lần 1 sai: res0=%+v res1=%+v", res0, res1)
	}
	if !res1.RefreshExpiresAt.Equal(env.now.Add(30 * 24 * time.Hour)) {
		t.Errorf("RefreshExpiresAt lần 1 = %v, muốn %v", res1.RefreshExpiresAt, env.now.Add(30*24*time.Hour))
	}
	var oldPhien, newPhien auth.Phien
	if err := env.db.Collection(auth.CollectionPhien).FindOne(env.ctx, bson.M{"_id": res0.SessionID}).Decode(&oldPhien); err != nil {
		t.Fatalf("đọc phien cũ lỗi: %v", err)
	}
	if !oldPhien.DaThuHoi || oldPhien.ThayTheBoiID == nil || *oldPhien.ThayTheBoiID != res1.SessionID || oldPhien.ThuHoiLuc == nil || !oldPhien.ThuHoiLuc.Equal(env.now) {
		t.Fatalf("phien cũ chưa được đánh dấu rotate: %+v", oldPhien)
	}
	if err := env.db.Collection(auth.CollectionPhien).FindOne(env.ctx, bson.M{"_id": res1.SessionID}).Decode(&newPhien); err != nil {
		t.Fatalf("đọc phien mới lỗi: %v", err)
	}
	if newPhien.DaThuHoi || newPhien.FamilyID != res0.FamilyID || newPhien.TokenHash != auth.HashToken(res1.RefreshToken) {
		t.Fatalf("phien mới sai: %+v", newPhien)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, res1.AccessToken); err != nil {
		t.Fatalf("access mới không xác thực được: %v", err)
	}

	// Trong grace window: dùng lại rt0 trả idempotent cùng successor, không tạo phiên mới.
	env.advance(5 * time.Second)
	res1b, err := env.svc.Refresh(env.ctx, rt0)
	if err != nil {
		t.Fatalf("Refresh lại rt0 trong grace lỗi: %v", err)
	}
	if res1b.RefreshToken != res1.RefreshToken || res1b.SessionID != res1.SessionID {
		t.Fatalf("grace phải trả idempotent successor: res1=%+v res1b=%+v", res1, res1b)
	}
	if n, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"familyId": res0.FamilyID}); n != 2 {
		t.Errorf("grace không được tạo thêm phiên: count=%d, muốn 2", n)
	}

	// Rotate tiếp rt1 → rt2; sau đó dùng lại rt0 (successor cũ đã rotate) → reuse thu hồi cả họ.
	env.advance(time.Second)
	res2, err := env.svc.Refresh(env.ctx, res1.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh lần 2 lỗi: %v", err)
	}
	if res2.RefreshToken == res1.RefreshToken || res2.SessionID == res1.SessionID || res2.FamilyID != res0.FamilyID {
		t.Fatalf("rotation lần 2 sai: %+v", res2)
	}
	// Họ khác (đăng nhập mới) không bị ảnh hưởng.
	otherFamily, err := env.svc.Login(env.ctx, "refresh@example.com", "MatKhau2026")
	if err != nil {
		t.Fatalf("Login họ khác lỗi: %v", err)
	}
	env.advance(time.Second)
	if _, err := env.svc.Refresh(env.ctx, rt0); !errors.Is(err, auth.ErrRefreshReuse) {
		t.Fatalf("dùng lại rt0 ngoài vòng successor err = %v, muốn ErrRefreshReuse", err)
	}
	var familyPhien []auth.Phien
	cur, err := env.db.Collection(auth.CollectionPhien).Find(env.ctx, bson.M{"familyId": res0.FamilyID})
	if err != nil {
		t.Fatalf("đọc họ phiên lỗi: %v", err)
	}
	if err := cur.All(env.ctx, &familyPhien); err != nil {
		t.Fatalf("decode họ phiên lỗi: %v", err)
	}
	for _, p := range familyPhien {
		if !p.DaThuHoi {
			t.Errorf("reuse phải thu hồi mọi phiên trong họ, còn active: %+v", p)
		}
	}
	if _, err := env.svc.Refresh(env.ctx, res2.RefreshToken); err == nil {
		t.Error("refresh token mới nhất trong họ đã bị thu hồi phải lỗi")
	}
	if _, _, err := env.svc.Authenticate(env.ctx, res2.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("access trong họ bị thu hồi err = %v, muốn ErrTokenInvalid", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, otherFamily.AccessToken); err != nil {
		t.Errorf("họ phiên khác không được bị thu hồi: %v", err)
	}

	// Ngoài grace window → reuse detection thu hồi họ.
	resA, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "ngoai-grace@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register user 2 lỗi: %v", err)
	}
	resB, err := env.svc.Refresh(env.ctx, resA.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh user 2 lỗi: %v", err)
	}
	env.advance(16 * time.Second)
	if _, err := env.svc.Refresh(env.ctx, resA.RefreshToken); !errors.Is(err, auth.ErrRefreshReuse) {
		t.Fatalf("reuse ngoài grace err = %v, muốn ErrRefreshReuse", err)
	}
	if _, err := env.svc.Refresh(env.ctx, resB.RefreshToken); err == nil {
		t.Error("họ user 2 phải bị thu hồi sau reuse ngoài grace")
	}

	// Refresh token hết hạn (quá 30 ngày) bị từ chối.
	resExp, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "het-han@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register user hết hạn lỗi: %v", err)
	}
	env.advance(30*24*time.Hour + time.Minute)
	if _, err := env.svc.Refresh(env.ctx, resExp.RefreshToken); !errors.Is(err, auth.ErrRefreshInvalid) {
		t.Errorf("refresh hết hạn err = %v, muốn ErrRefreshInvalid", err)
	}
}

func TestAuthGoogleResolveAutoLinkCases(t *testing.T) {
	env := newAuthEnv(t, 15*time.Second)

	// 1. Email chưa có tài khoản → tạo mới vai trò user, không mật khẩu.
	newRes, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-sub-1", Email: "GoogleMoi@Example.com", EmailVerified: true, Name: "Google Mới", Picture: "https://example.com/a.png",
	})
	if err != nil {
		t.Fatalf("ResolveGoogleUser tạo mới lỗi: %v", err)
	}
	newView := newRes.User.View()
	if newView.Email != "googlemoi@example.com" || newView.VaiTro != auth.VaiTroUser || !newView.EmailDaXacMinh ||
		newView.CoMatKhau || !newView.CoGoogle || newRes.User.GoogleID != "google-sub-1" ||
		newRes.User.MatKhauHash != "" || newRes.User.AnhDaiDien != "https://example.com/a.png" {
		t.Fatalf("user Google mới sai: %+v / %+v", newRes.User, newView)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, newRes.AccessToken); err != nil {
		t.Fatalf("access user Google mới lỗi: %v", err)
	}

	// Cùng sub, email Google đổi → vẫn đăng nhập đúng user, không đổi email/không tạo user mới.
	sameSub, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-sub-1", Email: "da-doi@example.com", EmailVerified: true, Name: "Tên Đổi",
	})
	if err != nil {
		t.Fatalf("ResolveGoogleUser cùng sub lỗi: %v", err)
	}
	if sameSub.User.ID != newRes.User.ID || sameSub.User.Email != "googlemoi@example.com" || sameSub.SessionID == newRes.SessionID {
		t.Errorf("cùng sub phải đăng nhập cùng user, giữ email: %+v", sameSub.User)
	}

	// 2. email_verified=false → từ chối, không tạo user.
	if _, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-sub-unverified", Email: "chuaxacminh-google@example.com", EmailVerified: false,
	}); !errors.Is(err, auth.ErrGoogleEmailUnverified) {
		t.Errorf("Google email chưa xác minh err = %v, muốn ErrGoogleEmailUnverified", err)
	}
	if n, _ := env.db.Collection(auth.CollectionNguoiDung).CountDocuments(env.ctx, bson.M{"email": "chuaxacminh-google@example.com"}); n != 0 {
		t.Errorf("email Google chưa xác minh không được tạo user: %d", n)
	}

	// 3. Tài khoản đã xác minh + có mật khẩu trùng email → tự liên kết, vô hiệu hoá mật khẩu, thu hồi phiên cũ, thông báo email.
	pwRes, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "lienket@example.com", Password: "MatKhau2026", TenHienThi: "Liên Kết"})
	if err != nil {
		t.Fatalf("Register lienket lỗi: %v", err)
	}
	verifyUserForTest(t, env, pwRes.User.ID)
	oldLogin, err := env.svc.Login(env.ctx, "lienket@example.com", "MatKhau2026")
	if err != nil {
		t.Fatalf("Login lienket lỗi: %v", err)
	}
	linkRes, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-link-1", Email: "LIENKET@example.com", EmailVerified: true, Name: "Liên Kết Google",
	})
	if err != nil {
		t.Fatalf("ResolveGoogleUser liên kết lỗi: %v", err)
	}
	linkView := linkRes.User.View()
	if linkRes.User.ID != pwRes.User.ID || linkRes.User.GoogleID != "google-link-1" || !linkView.EmailDaXacMinh ||
		linkView.CoMatKhau || !linkView.CoGoogle || linkRes.User.MatKhauHash != "" {
		t.Fatalf("liên kết Google với tài khoản hiện có sai: %+v / %+v", linkRes.User, linkView)
	}
	var rawUser bson.M
	if err := env.db.Collection(auth.CollectionNguoiDung).FindOne(env.ctx, bson.M{"_id": pwRes.User.ID}).Decode(&rawUser); err != nil {
		t.Fatalf("decode raw user lỗi: %v", err)
	}
	if _, exists := rawUser["matKhauHash"]; exists {
		t.Error("vô hiệu hoá mật khẩu phải bỏ hẳn trường matKhauHash")
	}
	if _, err := env.svc.Refresh(env.ctx, oldLogin.RefreshToken); err == nil {
		t.Error("phiên cũ phải bị thu hồi khi liên kết Google")
	}
	if _, _, err := env.svc.Authenticate(env.ctx, oldLogin.AccessToken); !errors.Is(err, auth.ErrTokenInvalid) {
		t.Errorf("access cũ phải bị thu hồi: %v", err)
	}
	if _, err := env.svc.Login(env.ctx, "lienket@example.com", "MatKhau2026"); !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Errorf("mật khẩu cũ phải bị vô hiệu: %v", err)
	}
	if _, _, err := env.svc.Authenticate(env.ctx, linkRes.AccessToken); err != nil {
		t.Errorf("phiên Google mới phải hoạt động: %v", err)
	}
	notifications := outboxEmailsFor(t, env.ctx, env.db, pwRes.User.ID, "ThongBaoLienKetGoogle")
	if len(notifications) != 1 || notifications[0].DuLieu["email"] != "lienket@example.com" {
		t.Fatalf("outbox thông báo liên kết Google sai: %+v", notifications)
	}

	// 4. Tài khoản chưa xác minh email + có mật khẩu trùng email Google → cũng liên kết, vô hiệu hoá mật khẩu, thu hồi phiên, thông báo.
	unverifiedReg, err := env.svc.Register(env.ctx, auth.RegisterInput{Email: "chua-xac-minh@example.com", Password: "MatKhau2026"})
	if err != nil {
		t.Fatalf("Register chưa xác minh lỗi: %v", err)
	}
	oldUnverified := unverifiedReg
	unverifiedLink, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-link-unverified", Email: "chua-xac-minh@example.com", EmailVerified: true, Name: "Chưa Xác Minh",
	})
	if err != nil {
		t.Fatalf("ResolveGoogleUser chưa xác minh lỗi: %v", err)
	}
	if unverifiedLink.User.ID != unverifiedReg.User.ID || !unverifiedLink.User.EmailDaXacMinh || unverifiedLink.User.MatKhauHash != "" {
		t.Fatalf("liên kết tài khoản chưa xác minh sai: %+v", unverifiedLink.User)
	}
	if _, err := env.svc.Refresh(env.ctx, oldUnverified.RefreshToken); err == nil {
		t.Error("phiên cũ của tài khoản chưa xác minh phải bị thu hồi")
	}
	if got := outboxEmailsFor(t, env.ctx, env.db, unverifiedReg.User.ID, "ThongBaoLienKetGoogle"); len(got) != 1 {
		t.Errorf("phải gửi thông báo liên kết cho tài khoản chưa xác minh: %d", len(got))
	}

	// 5. Email trùng nhưng tài khoản đã liên kết Google sub khác → ErrGoogleConflict, không ghi đè.
	conflictEmail := newRes.User.Email
	if _, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{
		Sub: "google-sub-khac", Email: conflictEmail, EmailVerified: true,
	}); !errors.Is(err, auth.ErrGoogleConflict) {
		t.Errorf("xung đột Google sub err = %v, muốn ErrGoogleConflict", err)
	}
	var stillLinked auth.NguoiDung
	if err := env.db.Collection(auth.CollectionNguoiDung).FindOne(env.ctx, bson.M{"_id": newRes.User.ID}).Decode(&stillLinked); err != nil || stillLinked.GoogleID != "google-sub-1" {
		t.Errorf("GoogleID không được ghi đè: %+v err=%v", stillLinked, err)
	}

	// 6. Tài khoản bị khoá → từ chối Google login, không tạo phiên.
	if _, err := env.db.Collection(auth.CollectionNguoiDung).UpdateOne(env.ctx, bson.M{"_id": newRes.User.ID}, bson.M{"$set": bson.M{"biKhoa": true}}); err != nil {
		t.Fatalf("khoá user Google lỗi: %v", err)
	}
	sessionsBefore, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": newRes.User.ID})
	if _, err := env.svc.ResolveGoogleUser(env.ctx, auth.GoogleProfile{Sub: "google-sub-1", Email: conflictEmail, EmailVerified: true}); !errors.Is(err, auth.ErrAccountLocked) {
		t.Errorf("Google login user bị khoá err = %v, muốn ErrAccountLocked", err)
	}
	sessionsAfter, _ := env.db.Collection(auth.CollectionPhien).CountDocuments(env.ctx, bson.M{"nguoiDungId": newRes.User.ID})
	if sessionsAfter != sessionsBefore {
		t.Errorf("user bị khoá không được tạo phiên mới: before=%d after=%d", sessionsBefore, sessionsAfter)
	}
}
