package auth

import (
	"context"
	"errors"

	"golang.org/x/crypto/bcrypt"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"

	"learn-hub-api/internal/dao"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model"
	"learn-hub-api/internal/model/do"
	"learn-hub-api/internal/model/entity"
	"learn-hub-api/internal/service"
	"learn-hub-api/utility"
)

type sAuth struct{}

func init() {
	service.RegisterAuth(New())
}

func New() *sAuth {
	return &sAuth{}
}

// Register 用户注册
func (s *sAuth) Register(ctx context.Context, in model.AuthRegisterInput) (out *entity.Users, err error) {
	// 1. 校验邮箱验证码
	ok, err := service.VerifyCode().VerifyCode(
		ctx,
		in.Email,
		enums.VerifyCodeChannelEmail,
		enums.VerifyCodeBizRegister,
		in.VerifyCode,
	)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.register.verify-code-error"))
	}

	// 2. 检查用户名是否已存在
	count, err := dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Username, in.Username).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.register.username-exist"))
	}

	// 3. 检查手机号是否已存在
	count, err = dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Phone, in.Phone).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.register.phone-exist"))
	}

	// 4. 检查邮箱是否已存在
	count, err = dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Email, in.Email).
		Count()
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.register.email-exist"))
	}

	// 5. 密码加密
	passwordHash, err := s.hashPassword(in.Password)
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.register.password-encrypt-fail"))
	}

	// 6. 插入用户记录
	lastInsertId, err := dao.Users.Ctx(ctx).Data(do.Users{
		Username:     in.Username,
		Nickname:     in.Nickname,
		Phone:        in.Phone,
		Email:        in.Email,
		PasswordHash: passwordHash,
		Status:       int(enums.UserStatusActive),
	}).InsertAndGetId()
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.register.create-user-fail"))
	}

	// 7. 查询并返回创建的用户
	out = &entity.Users{}
	err = dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Id, lastInsertId).
		Scan(out)
	if err != nil {
		return nil, err
	}

	return out, nil
}

// hashPassword 使用 bcrypt 对密码进行哈希
func (s *sAuth) hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

// checkPassword 验证密码是否匹配
func (s *sAuth) checkPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// Login 用户登录
func (s *sAuth) Login(ctx context.Context, in model.AuthLoginInput) (out *model.AuthLoginOutput, err error) {
	// 1. 通过用户名或手机号查询用户
	var user *entity.Users
	err = dao.Users.Ctx(ctx).
		WhereOr(dao.Users.Columns().Username, in.Account).
		WhereOr(dao.Users.Columns().Phone, in.Account).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.login.invalid-credentials"))
	}

	// 2. 检查用户状态
	if user.Status != int(enums.UserStatusActive) {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.login.account-disabled"))
	}

	// 3. 验证密码
	if !s.checkPassword(user.PasswordHash, in.Password) {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.login.invalid-credentials"))
	}

	// 4. 生成 JWT Token
	secret := g.Cfg().MustGet(ctx, "jwt.secret").String()
	expireSeconds := g.Cfg().MustGet(ctx, "jwt.expireSeconds", 7200).Int64()
	refreshExpireSeconds := g.Cfg().MustGet(ctx, "jwt.refreshExpireSeconds", 604800).Int64() // 默认7天
	issuer := g.Cfg().MustGet(ctx, "jwt.issuer", "learn-hub").String()

	accessClaims := utility.BuildClaims(user.Id, "", expireSeconds, issuer)
	accessToken, err := utility.GenerateToken(secret, accessClaims)
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.login.generate-access-token-fail"))
	}

	refreshClaims := utility.BuildClaims(user.Id, "", refreshExpireSeconds, issuer)
	refreshToken, err := utility.GenerateToken(secret, refreshClaims)
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.login.generate-refresh-token-fail"))
	}

	return &model.AuthLoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

// RefreshToken 刷新 Token
func (s *sAuth) RefreshToken(ctx context.Context, tokenStr string) (out *model.AuthLoginOutput, err error) {
	if tokenStr == "" {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.token-empty"))
	}

	secret := g.Cfg().MustGet(ctx, "jwt.secret").String()

	// 1. 解析 RefreshToken
	token, err := jwt.ParseWithClaims(
		tokenStr,
		&utility.UserClaims{},
		func(token *jwt.Token) (any, error) {
			return []byte(secret), nil
		},
	)

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.token-expired"))
		}
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.token-invalid"))
	}

	claims, ok := token.Claims.(*utility.UserClaims)
	if !ok || !token.Valid {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.token-invalid"))
	}

	// 2. 根据 JWT 的 user_id 获取最新状态
	var user *entity.Users
	err = dao.Users.Ctx(ctx).
		Where(dao.Users.Columns().Id, claims.UserId).
		Scan(&user)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.refresh.user-notfound"))
	}
	if user.Status != int(enums.UserStatusActive) {
		return nil, gerror.NewCode(gcode.CodeValidationFailed, utility.GetLocaleT("auth.login.account-disabled"))
	}

	// 3. 重新签发 AccessToken 和 RefreshToken
	expireSeconds := g.Cfg().MustGet(ctx, "jwt.expireSeconds", 7200).Int64()
	refreshExpireSeconds := g.Cfg().MustGet(ctx, "jwt.refreshExpireSeconds", 604800).Int64()
	issuer := g.Cfg().MustGet(ctx, "jwt.issuer", "learn-hub").String()

	accessClaims := utility.BuildClaims(user.Id, "", expireSeconds, issuer)
	accessToken, err := utility.GenerateToken(secret, accessClaims)
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.login.generate-access-token-fail"))
	}

	refreshClaims := utility.BuildClaims(user.Id, "", refreshExpireSeconds, issuer)
	refreshToken, err := utility.GenerateToken(secret, refreshClaims)
	if err != nil {
		return nil, gerror.Wrap(err, utility.GetLocaleT("auth.login.generate-refresh-token-fail"))
	}

	return &model.AuthLoginOutput{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}
