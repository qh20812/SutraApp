package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"go.mongodb.org/mongo-driver/v2/bson"

	"sutraapp/server/internal/database"
	"sutraapp/server/internal/ids"
	"sutraapp/server/internal/outbox"
)

const (
	DefaultRefreshTTL   = 30 * 24 * time.Hour
	DefaultRefreshGrace = 15 * time.Second
)

var (
	errRotationRace = errors.New("phiên đã được xoay vòng đồng thời")
	emailPattern    = regexp.MustCompile(`^[a-z0-9.!#$%&'*+/=?^_` + "`" + `{|}~-]+@[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+$`)
	dummyHashValue  = sync.OnceValue(func() string {
		h, _ := HashPassword("SutraAppDummy2026")
		return h
	})
)

type RegisterInput struct {
	Email      string
	Password   string
	TenHienThi string
}

type ProfileInput struct {
	TenHienThi *string
	MuiGio     *string
}

type GoogleProfile struct {
	Sub           string
	Email         string
	Name          string
	Picture       string
	EmailVerified bool
}

type AuthResult struct {
	User             NguoiDung
	SessionID        bson.ObjectID
	FamilyID         string
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
}

type UserView struct {
	ID             string  `json:"id"`
	Email          string  `json:"email"`
	VaiTro         string  `json:"vaiTro"`
	TenHienThi     *string `json:"tenHienThi"`
	AnhDaiDien     *string `json:"anhDaiDien"`
	MuiGio         string  `json:"muiGio"`
	EmailDaXacMinh bool    `json:"emailDaXacMinh"`
	CoMatKhau      bool    `json:"coMatKhau"`
	CoGoogle       bool    `json:"coGoogle"`
	BiKhoa         bool    `json:"biKhoa"`
}

func (u NguoiDung) View() UserView {
	view := UserView{
		ID:             u.ID.Hex(),
		Email:          u.Email,
		VaiTro:         u.VaiTro,
		MuiGio:         u.MuiGio,
		EmailDaXacMinh: u.EmailDaXacMinh,
		CoMatKhau:      u.MatKhauHash != "",
		CoGoogle:       u.GoogleID != "",
		BiKhoa:         u.BiKhoa,
	}
	if strings.TrimSpace(u.TenHienThi) != "" {
		v := u.TenHienThi
		view.TenHienThi = &v
	}
	if strings.TrimSpace(u.AnhDaiDien) != "" {
		v := u.AnhDaiDien
		view.AnhDaiDien = &v
	}
	return view
}

type AuthOption func(*AuthService)

func WithAuthClock(now func() time.Time) AuthOption {
	return func(s *AuthService) {
		if now != nil {
			s.now = now
		}
	}
}

func WithRefreshTTL(d time.Duration) AuthOption {
	return func(s *AuthService) {
		if d > 0 {
			s.refreshTTL = d
		}
	}
}

func WithRefreshGrace(d time.Duration) AuthOption {
	return func(s *AuthService) {
		if d >= 0 {
			s.graceWindow = d
		}
	}
}

type AuthService struct {
	db          *database.DB
	repo        *Repository
	issuer      *TokenIssuer
	queue       *outbox.Queue
	now         func() time.Time
	refreshTTL  time.Duration
	graceWindow time.Duration
}

func NewAuthService(db *database.DB, issuer *TokenIssuer, q *outbox.Queue, opts ...AuthOption) *AuthService {
	if q == nil {
		q = outbox.NewQueue(db)
	}
	s := &AuthService{
		db:          db,
		repo:        NewRepository(db),
		issuer:      issuer,
		queue:       q,
		now:         time.Now,
		refreshTTL:  DefaultRefreshTTL,
		graceWindow: DefaultRefreshGrace,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *AuthService) EnsureIndexes(ctx context.Context) error {
	return s.repo.EnsureIndexes(ctx)
}

func (s *AuthService) AccessTTL() time.Duration {
	return s.issuer.TTL()
}

func (s *AuthService) RefreshTTL() time.Duration {
	return s.refreshTTL
}

func (s *AuthService) GetUser(ctx context.Context, id bson.ObjectID) (NguoiDung, error) {
	return s.repo.FindUserByID(ctx, id)
}

func normalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" || len(email) > 254 || !emailPattern.MatchString(email) {
		return "", validationErr("email", "INVALID_EMAIL", "Email không hợp lệ.")
	}
	return email, nil
}

func truncateRunes(s string, max int) string {
	if utf8.RuneCountInString(s) <= max {
		return s
	}
	runes := []rune(s)
	return string(runes[:max])
}

func (s *AuthService) enqueueEmail(ctx context.Context, loaiEmail, email string, userID bson.ObjectID) error {
	if _, err := s.queue.Enqueue(ctx, outbox.LoaiEmail, map[string]any{
		"loaiEmail":   loaiEmail,
		"nguoiDungId": userID.Hex(),
		"email":       email,
	}); err != nil {
		return fmt.Errorf("enqueue email %s: %w", loaiEmail, err)
	}
	return nil
}

func (s *AuthService) buildPhien(userID bson.ObjectID, familyID, rawRefresh string, now time.Time) Phien {
	return Phien{
		ID:          bson.NewObjectID(),
		NguoiDungID: userID,
		TokenHash:   HashToken(rawRefresh),
		FamilyID:    familyID,
		HetHan:      now.Add(s.refreshTTL),
		DaThuHoi:    false,
		TaoLuc:      now,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}

func (s *AuthService) issueResult(user NguoiDung, phien Phien, rawRefresh string) (AuthResult, error) {
	access, exp, err := s.issuer.Issue(user.ID, phien.ID, user.VaiTro)
	if err != nil {
		return AuthResult{}, err
	}
	return AuthResult{
		User:             user,
		SessionID:        phien.ID,
		FamilyID:         phien.FamilyID,
		AccessToken:      access,
		AccessExpiresAt:  exp,
		RefreshToken:     rawRefresh,
		RefreshExpiresAt: phien.HetHan,
	}, nil
}

func (s *AuthService) newFamilyID() (string, error) {
	fam, err := ids.NewULID()
	if err != nil {
		return "", fmt.Errorf("sinh familyId: %w", err)
	}
	return fam, nil
}

func (s *AuthService) startSession(ctx context.Context, user NguoiDung, familyID string) (AuthResult, error) {
	now := s.now().UTC()
	rawRefresh, err := GenerateToken()
	if err != nil {
		return AuthResult{}, err
	}
	if familyID == "" {
		familyID, err = s.newFamilyID()
		if err != nil {
			return AuthResult{}, err
		}
	}
	phien := s.buildPhien(user.ID, familyID, rawRefresh, now)
	if err := s.repo.InsertPhien(ctx, phien); err != nil {
		return AuthResult{}, err
	}
	return s.issueResult(user, phien, rawRefresh)
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (AuthResult, error) {
	email, err := normalizeEmail(in.Email)
	if err != nil {
		return AuthResult{}, err
	}
	if err := ValidatePassword(in.Password); err != nil {
		return AuthResult{}, err
	}
	ten := strings.TrimSpace(in.TenHienThi)
	if utf8.RuneCountInString(ten) > 80 {
		return AuthResult{}, validationErr("tenHienThi", "MAX_LENGTH", "Tên hiển thị tối đa 80 ký tự.")
	}
	hash, err := HashPassword(in.Password)
	if err != nil {
		return AuthResult{}, err
	}
	now := s.now().UTC()
	user := NguoiDung{
		ID:             bson.NewObjectID(),
		Email:          email,
		MatKhauHash:    hash,
		VaiTro:         VaiTroUser,
		BiKhoa:         false,
		EmailDaXacMinh: false,
		TenHienThi:     ten,
		MuiGio:         MuiGioMacDinh,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	rawRefresh, err := GenerateToken()
	if err != nil {
		return AuthResult{}, err
	}
	familyID, err := s.newFamilyID()
	if err != nil {
		return AuthResult{}, err
	}
	phien := s.buildPhien(user.ID, familyID, rawRefresh, now)
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.InsertUser(txCtx, user); err != nil {
			return err
		}
		if err := s.repo.InsertPhien(txCtx, phien); err != nil {
			return err
		}
		return s.enqueueEmail(txCtx, "XacMinhEmail", user.Email, user.ID)
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.issueResult(user, phien, rawRefresh)
}

func (s *AuthService) dummyVerify(password string) {
	_, _ = VerifyPassword(dummyHashValue(), password)
}

func (s *AuthService) Login(ctx context.Context, emailRaw, password string) (AuthResult, error) {
	email, err := normalizeEmail(emailRaw)
	if err != nil {
		return AuthResult{}, ErrInvalidCredentials
	}
	user, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		s.dummyVerify(password)
		return AuthResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return AuthResult{}, err
	}
	if user.MatKhauHash == "" {
		s.dummyVerify(password)
		return AuthResult{}, ErrInvalidCredentials
	}
	ok, err := VerifyPassword(user.MatKhauHash, password)
	if err != nil || !ok {
		return AuthResult{}, ErrInvalidCredentials
	}
	if user.BiKhoa {
		return AuthResult{}, ErrAccountLocked
	}
	return s.startSession(ctx, user, "")
}

func (s *AuthService) nextRefreshToken(current string) string {
	mac := hmac.New(sha256.New, s.issuer.secret)
	mac.Write([]byte("sutraapp-refresh-chain:"))
	mac.Write([]byte(current))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (AuthResult, error) {
	raw := strings.TrimSpace(refreshToken)
	if raw == "" {
		return AuthResult{}, ErrRefreshInvalid
	}
	for attempt := 0; attempt < 3; attempt++ {
		now := s.now().UTC()
		phien, err := s.repo.FindPhienByTokenHash(ctx, HashToken(raw))
		if errors.Is(err, ErrNotFound) {
			return AuthResult{}, ErrRefreshInvalid
		}
		if err != nil {
			return AuthResult{}, err
		}
		user, err := s.repo.FindUserByID(ctx, phien.NguoiDungID)
		if errors.Is(err, ErrNotFound) {
			return AuthResult{}, ErrRefreshInvalid
		}
		if err != nil {
			return AuthResult{}, err
		}
		if user.BiKhoa {
			return AuthResult{}, ErrAccountLocked
		}
		if !phien.HetHan.After(now) {
			return AuthResult{}, ErrRefreshInvalid
		}
		if !phien.DaThuHoi {
			nextRaw := s.nextRefreshToken(raw)
			next := s.buildPhien(user.ID, phien.FamilyID, nextRaw, now)
			err := s.db.WithTransaction(ctx, func(txCtx context.Context) error {
				ok, err := s.repo.MarkPhienRotated(txCtx, phien.ID, next.ID, now)
				if err != nil {
					return err
				}
				if !ok {
					return errRotationRace
				}
				return s.repo.InsertPhien(txCtx, next)
			})
			if errors.Is(err, errRotationRace) {
				continue
			}
			if err != nil {
				return AuthResult{}, err
			}
			return s.issueResult(user, next, nextRaw)
		}

		// Phiên đã thu hồi: không có successor (logout/đổi mật khẩu/reset) → không hợp lệ.
		if phien.ThayTheBoiID == nil || phien.ThuHoiLuc == nil {
			return AuthResult{}, ErrRefreshInvalid
		}
		// Trong grace window: trả idempotent successor còn active nếu token hiện tại là
		// chính token đã sinh ra successor đó (chuỗi HMAC xác định).
		if now.Sub(*phien.ThuHoiLuc) <= s.graceWindow {
			successor, err := s.repo.FindPhienByID(ctx, *phien.ThayTheBoiID)
			if err == nil && successor.FamilyID == phien.FamilyID && successor.NguoiDungID == user.ID &&
				!successor.DaThuHoi && successor.HetHan.After(now) {
				nextRaw := s.nextRefreshToken(raw)
				if HashToken(nextRaw) == successor.TokenHash {
					_ = s.repo.TouchPhien(ctx, successor.ID, now)
					return s.issueResult(user, successor, nextRaw)
				}
			} else if err != nil && !errors.Is(err, ErrNotFound) {
				return AuthResult{}, err
			}
		}
		// Reuse detection: thu hồi toàn bộ họ phiên.
		_ = s.repo.RevokeFamily(ctx, phien.FamilyID, now)
		return AuthResult{}, ErrRefreshReuse
	}
	return AuthResult{}, ErrRefreshInvalid
}

func (s *AuthService) Logout(ctx context.Context, sessionID bson.ObjectID) error {
	if sessionID.IsZero() {
		return nil
	}
	return s.repo.RevokePhien(ctx, sessionID, s.now().UTC())
}

func (s *AuthService) Authenticate(ctx context.Context, accessToken string) (NguoiDung, Phien, error) {
	claims, err := s.issuer.Parse(strings.TrimSpace(accessToken))
	if err != nil {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	userID, err := bson.ObjectIDFromHex(claims.Subject)
	if err != nil {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	sessionID, err := bson.ObjectIDFromHex(claims.SessionID)
	if err != nil {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	now := s.now().UTC()
	phien, err := s.repo.FindPhienByID(ctx, sessionID)
	if errors.Is(err, ErrNotFound) {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	if err != nil {
		return NguoiDung{}, Phien{}, err
	}
	if phien.NguoiDungID != userID || phien.DaThuHoi || !phien.HetHan.After(now) {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	user, err := s.repo.FindUserByID(ctx, userID)
	if errors.Is(err, ErrNotFound) {
		return NguoiDung{}, Phien{}, ErrTokenInvalid
	}
	if err != nil {
		return NguoiDung{}, Phien{}, err
	}
	if user.BiKhoa {
		return NguoiDung{}, Phien{}, ErrAccountLocked
	}
	_ = s.repo.TouchPhien(ctx, sessionID, now)
	return user, phien, nil
}

func (s *AuthService) VerifyEmail(ctx context.Context, rawToken string) error {
	raw := strings.TrimSpace(rawToken)
	if raw == "" {
		return ErrTokenInvalid
	}
	now := s.now().UTC()
	err := s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		tok, err := s.repo.ConsumeToken(txCtx, LoaiTokenXacMinhEmail, HashToken(raw), now)
		if err != nil {
			return err
		}
		if _, err := s.repo.FindUserByID(txCtx, tok.NguoiDungID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return ErrTokenInvalid
			}
			return err
		}
		if err := s.repo.UpdateUser(txCtx, tok.NguoiDungID, bson.M{"emailDaXacMinh": true}, nil, now); err != nil {
			return err
		}
		return s.repo.InvalidateUnusedTokens(txCtx, tok.NguoiDungID, LoaiTokenXacMinhEmail)
	})
	return err
}

func (s *AuthService) ForgotPassword(ctx context.Context, emailRaw string) error {
	email, err := normalizeEmail(emailRaw)
	if err != nil {
		return nil
	}
	user, err := s.repo.FindUserByEmail(ctx, email)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if user.MatKhauHash == "" {
		return nil
	}
	return s.enqueueEmail(ctx, "DatLaiMatKhau", user.Email, user.ID)
}

func (s *AuthService) ResetPassword(ctx context.Context, rawToken, newPassword string) error {
	if err := wrapField(ValidatePassword(newPassword), "newPassword"); err != nil {
		return err
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return wrapField(err, "newPassword")
	}
	raw := strings.TrimSpace(rawToken)
	if raw == "" {
		return ErrTokenInvalid
	}
	now := s.now().UTC()
	return s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		tok, err := s.repo.ConsumeToken(txCtx, LoaiTokenDatLaiMatKhau, HashToken(raw), now)
		if err != nil {
			return err
		}
		if _, err := s.repo.FindUserByID(txCtx, tok.NguoiDungID); err != nil {
			if errors.Is(err, ErrNotFound) {
				return ErrTokenInvalid
			}
			return err
		}
		if err := s.repo.UpdateUser(txCtx, tok.NguoiDungID, bson.M{"matKhauHash": hash}, nil, now); err != nil {
			return err
		}
		if err := s.repo.RevokeAllSessions(txCtx, tok.NguoiDungID, now); err != nil {
			return err
		}
		return s.repo.InvalidateUnusedTokens(txCtx, tok.NguoiDungID, LoaiTokenDatLaiMatKhau)
	})
}

func (s *AuthService) ChangePassword(ctx context.Context, userID, currentSessionID bson.ObjectID, currentPassword, newPassword string) error {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.MatKhauHash == "" {
		return ErrNoPassword
	}
	ok, err := VerifyPassword(user.MatKhauHash, currentPassword)
	if err != nil || !ok {
		return validationErr("currentPassword", "INVALID", "Mật khẩu hiện tại không đúng.")
	}
	if err := wrapField(ValidatePassword(newPassword), "newPassword"); err != nil {
		return err
	}
	hash, err := HashPassword(newPassword)
	if err != nil {
		return wrapField(err, "newPassword")
	}
	now := s.now().UTC()
	return s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.UpdateUser(txCtx, userID, bson.M{"matKhauHash": hash}, nil, now); err != nil {
			return err
		}
		return s.repo.RevokeOtherSessions(txCtx, userID, currentSessionID, now)
	})
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID bson.ObjectID, in ProfileInput) (NguoiDung, error) {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return NguoiDung{}, err
	}
	set := bson.M{}
	unset := bson.M{}
	if in.TenHienThi != nil {
		ten := strings.TrimSpace(*in.TenHienThi)
		if utf8.RuneCountInString(ten) > 80 {
			return NguoiDung{}, validationErr("tenHienThi", "MAX_LENGTH", "Tên hiển thị tối đa 80 ký tự.")
		}
		if ten == "" {
			unset["tenHienThi"] = ""
		} else {
			set["tenHienThi"] = ten
		}
	}
	if in.MuiGio != nil {
		tz := strings.TrimSpace(*in.MuiGio)
		if tz == "" {
			return NguoiDung{}, validationErr("muiGio", "REQUIRED", "Múi giờ không được để trống.")
		}
		if _, err := time.LoadLocation(tz); err != nil {
			return NguoiDung{}, validationErr("muiGio", "INVALID_TIMEZONE", "Múi giờ không hợp lệ.")
		}
		set["muiGio"] = tz
	}
	if len(set) == 0 && len(unset) == 0 {
		return user, nil
	}
	if err := s.repo.UpdateUser(ctx, userID, set, unset, s.now().UTC()); err != nil {
		return NguoiDung{}, err
	}
	return s.repo.FindUserByID(ctx, userID)
}

func (s *AuthService) ResendVerification(ctx context.Context, userID bson.ObjectID) error {
	user, err := s.repo.FindUserByID(ctx, userID)
	if err != nil {
		return err
	}
	if user.EmailDaXacMinh {
		return nil
	}
	return s.enqueueEmail(ctx, "XacMinhEmail", user.Email, user.ID)
}

func (s *AuthService) ResolveGoogleUser(ctx context.Context, profile GoogleProfile) (AuthResult, error) {
	sub := strings.TrimSpace(profile.Sub)
	if sub == "" || len(sub) > 255 {
		return AuthResult{}, validationErr("sub", "REQUIRED", "Thiếu mã định danh Google hợp lệ.")
	}
	email, err := normalizeEmail(profile.Email)
	if err != nil {
		return AuthResult{}, err
	}
	if !profile.EmailVerified {
		return AuthResult{}, ErrGoogleEmailUnverified
	}
	name := truncateRunes(strings.TrimSpace(profile.Name), 80)
	picture := strings.TrimSpace(profile.Picture)
	now := s.now().UTC()

	if existing, err := s.repo.FindUserByGoogleID(ctx, sub); err == nil {
		if existing.BiKhoa {
			return AuthResult{}, ErrAccountLocked
		}
		return s.startSession(ctx, existing, "")
	} else if !errors.Is(err, ErrNotFound) {
		return AuthResult{}, err
	}

	byEmail, err := s.repo.FindUserByEmail(ctx, email)
	if err == nil {
		if byEmail.BiKhoa {
			return AuthResult{}, ErrAccountLocked
		}
		if byEmail.GoogleID != "" && byEmail.GoogleID != sub {
			return AuthResult{}, ErrGoogleConflict
		}
		hadPassword := byEmail.MatKhauHash != ""
		wasUnverified := !byEmail.EmailDaXacMinh
		rawRefresh, err := GenerateToken()
		if err != nil {
			return AuthResult{}, err
		}
		familyID, err := s.newFamilyID()
		if err != nil {
			return AuthResult{}, err
		}
		phien := s.buildPhien(byEmail.ID, familyID, rawRefresh, now)
		set := bson.M{"googleId": sub, "emailDaXacMinh": true}
		if strings.TrimSpace(byEmail.TenHienThi) == "" && name != "" {
			set["tenHienThi"] = name
		}
		if strings.TrimSpace(byEmail.AnhDaiDien) == "" && picture != "" {
			set["anhDaiDien"] = picture
		}
		var unset bson.M
		if hadPassword {
			unset = bson.M{"matKhauHash": ""}
		}
		err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
			if err := s.repo.UpdateUser(txCtx, byEmail.ID, set, unset, now); err != nil {
				return err
			}
			if hadPassword || wasUnverified {
				if err := s.repo.RevokeAllSessions(txCtx, byEmail.ID, now); err != nil {
					return err
				}
			}
			if err := s.enqueueEmail(txCtx, "ThongBaoLienKetGoogle", byEmail.Email, byEmail.ID); err != nil {
				return err
			}
			return s.repo.InsertPhien(txCtx, phien)
		})
		if err != nil {
			return AuthResult{}, err
		}
		updated := byEmail
		updated.GoogleID = sub
		updated.EmailDaXacMinh = true
		updated.MatKhauHash = ""
		if strings.TrimSpace(updated.TenHienThi) == "" && name != "" {
			updated.TenHienThi = name
		}
		if strings.TrimSpace(updated.AnhDaiDien) == "" && picture != "" {
			updated.AnhDaiDien = picture
		}
		updated.UpdatedAt = now
		return s.issueResult(updated, phien, rawRefresh)
	}
	if !errors.Is(err, ErrNotFound) {
		return AuthResult{}, err
	}

	user := NguoiDung{
		ID:             bson.NewObjectID(),
		Email:          email,
		GoogleID:       sub,
		VaiTro:         VaiTroUser,
		BiKhoa:         false,
		EmailDaXacMinh: true,
		TenHienThi:     name,
		AnhDaiDien:     picture,
		MuiGio:         MuiGioMacDinh,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	rawRefresh, err := GenerateToken()
	if err != nil {
		return AuthResult{}, err
	}
	familyID, err := s.newFamilyID()
	if err != nil {
		return AuthResult{}, err
	}
	phien := s.buildPhien(user.ID, familyID, rawRefresh, now)
	err = s.db.WithTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.InsertUser(txCtx, user); err != nil {
			return err
		}
		return s.repo.InsertPhien(txCtx, phien)
	})
	if err != nil {
		return AuthResult{}, err
	}
	return s.issueResult(user, phien, rawRefresh)
}
