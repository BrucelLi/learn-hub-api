package verify_code

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gtime"

	"learn-hub-api/internal/consts"
	"learn-hub-api/internal/dao"
	"learn-hub-api/internal/enums"
	"learn-hub-api/internal/model/do"
	"learn-hub-api/internal/service"
)

type sVerifyCode struct{}

func init() {
	service.RegisterVerifyCode(New())
}

func New() *sVerifyCode {
	return &sVerifyCode{}
}

// SendCode 发送验证码
func (s *sVerifyCode) SendCode(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType) error {
	// 1. 频率限制检查
	if err := s.checkRateLimit(ctx, target, channel); err != nil {
		return err
	}

	// 2. 生成验证码
	code := s.generateCode(consts.VerifyCodeLength)

	// 3. 存储到 Redis
	if err := s.storeToRedis(ctx, target, channel, bizType, code); err != nil {
		return err
	}

	// 4. 获取客户端 IP
	ip := s.getClientIP(ctx)

	// 5. 发送验证码（当前仅日志输出）
	sendStatus := enums.VerifyCodeSendStatusSuccess
	if err := s.doSend(ctx, target, channel, code); err != nil {
		sendStatus = enums.VerifyCodeSendStatusFail
		// 发送失败时清除 Redis 中的验证码
		s.removeFromRedis(ctx, target, channel, bizType)
		// 记录失败日志
		_ = s.saveLog(ctx, target, channel, bizType, code, ip, sendStatus)
		return gerror.NewCodef(gcode.New(consts.CodeVerifyCodeSendFailed, "", nil), "验证码发送失败")
	}

	// 6. 记录发送历史
	if err := s.saveLog(ctx, target, channel, bizType, code, ip, sendStatus); err != nil {
		g.Log().Errorf(ctx, "保存验证码发送日志失败: %v", err)
	}

	return nil
}

// VerifyCode 校验验证码
func (s *sVerifyCode) VerifyCode(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType, code string) (bool, error) {
	redisKey := s.buildRedisKey(target, channel, bizType)
	redis := g.Redis()

	val, err := redis.Get(ctx, redisKey)
	if err != nil {
		return false, gerror.Wrap(err, "获取验证码失败")
	}

	if val.IsNil() || val.IsEmpty() {
		return false, gerror.NewCodef(gcode.New(consts.CodeVerifyCodeExpired, "", nil), "验证码已过期或不存在")
	}

	if val.String() != code {
		return false, gerror.NewCodef(gcode.New(consts.CodeVerifyCodeInvalid, "", nil), "验证码错误")
	}

	// 校验成功，删除验证码（一次性使用）
	_, _ = redis.Del(ctx, redisKey)

	return true, nil
}

// checkRateLimit 频率限制检查
func (s *sVerifyCode) checkRateLimit(ctx context.Context, target string, channel enums.VerifyCodeChannel) error {
	redis := g.Redis()
	prefix := consts.VerifyCodeRateLimitPrefix + string(channel) + ":" + target

	// 检查每分钟限制
	minuteKey := prefix + ":minute"
	minuteCount, err := redis.Get(ctx, minuteKey)
	if err != nil {
		return gerror.Wrap(err, "检查频率限制失败")
	}
	if !minuteCount.IsNil() && minuteCount.Int() >= consts.VerifyCodeRateLimitMinute {
		return gerror.NewCodef(gcode.New(consts.CodeVerifyCodeTooFrequent, "", nil), "发送过于频繁，请%d秒后再试", 60)
	}

	// 检查每小时限制
	hourKey := prefix + ":hour"
	hourCount, err := redis.Get(ctx, hourKey)
	if err != nil {
		return gerror.Wrap(err, "检查频率限制失败")
	}
	if !hourCount.IsNil() && hourCount.Int() >= consts.VerifyCodeRateLimitHour {
		return gerror.NewCodef(gcode.New(consts.CodeVerifyCodeTooFrequent, "", nil), "发送次数过多，请稍后再试")
	}

	// 检查每天限制
	dayKey := prefix + ":day"
	dayCount, err := redis.Get(ctx, dayKey)
	if err != nil {
		return gerror.Wrap(err, "检查频率限制失败")
	}
	if !dayCount.IsNil() && dayCount.Int() >= consts.VerifyCodeRateLimitDay {
		return gerror.NewCodef(gcode.New(consts.CodeVerifyCodeTooFrequent, "", nil), "今日发送次数已达上限")
	}

	// 递增计数器
	if err := s.incrementRateLimit(ctx, minuteKey, 60); err != nil {
		return err
	}
	if err := s.incrementRateLimit(ctx, hourKey, 3600); err != nil {
		return err
	}
	if err := s.incrementRateLimit(ctx, dayKey, 86400); err != nil {
		return err
	}

	return nil
}

// incrementRateLimit 递增频率限制计数器
func (s *sVerifyCode) incrementRateLimit(ctx context.Context, key string, expireSeconds int64) error {
	redis := g.Redis()

	val, err := redis.Incr(ctx, key)
	if err != nil {
		return gerror.Wrap(err, "递增频率限制计数器失败")
	}

	// 首次设置时添加过期时间
	if val == 1 {
		_, err = redis.Expire(ctx, key, expireSeconds)
		if err != nil {
			return gerror.Wrap(err, "设置频率限制过期时间失败")
		}
	}

	return nil
}

// generateCode 生成指定长度的随机数字验证码
func (s *sVerifyCode) generateCode(length int) string {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := ""
	for i := 0; i < length; i++ {
		code += fmt.Sprintf("%d", r.Intn(10))
	}
	return code
}

// buildRedisKey 构建 Redis 存储 Key
func (s *sVerifyCode) buildRedisKey(target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType) string {
	return consts.VerifyCodeRedisPrefix + string(bizType) + ":" + string(channel) + ":" + target
}

// storeToRedis 存储验证码到 Redis
func (s *sVerifyCode) storeToRedis(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType, code string) error {
	redis := g.Redis()
	key := s.buildRedisKey(target, channel, bizType)

	// 获取过期时间
	expire, ok := enums.VerifyCodeExpireMap[bizType]
	if !ok {
		expire = 10 * time.Minute // 默认10分钟
	}

	err := redis.SetEX(ctx, key, code, int64(expire.Seconds()))
	if err != nil {
		return gerror.Wrap(err, "存储验证码到Redis失败")
	}

	return nil
}

// removeFromRedis 从 Redis 删除验证码
func (s *sVerifyCode) removeFromRedis(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType) {
	redis := g.Redis()
	key := s.buildRedisKey(target, channel, bizType)
	_, _ = redis.Del(ctx, key)
}

// doSend 执行实际的验证码发送（当前仅日志输出）
func (s *sVerifyCode) doSend(ctx context.Context, target string, channel enums.VerifyCodeChannel, code string) error {
	switch channel {
	case enums.VerifyCodeChannelEmail:
		g.Log().Infof(ctx, "[验证码] 向邮箱 %s 发送验证码: %s", target, code)
	case enums.VerifyCodeChannelSMS:
		g.Log().Infof(ctx, "[验证码] 向手机号 %s 发送验证码: %s", target, code)
	default:
		return gerror.Newf("不支持的发送通道: %s", channel)
	}
	// TODO: 接入实际的邮件/短信发送服务
	return nil
}

// getClientIP 获取客户端 IP
func (s *sVerifyCode) getClientIP(ctx context.Context) string {
	r := ghttp.RequestFromCtx(ctx)
	if r != nil {
		return r.GetClientIp()
	}
	return ""
}

// saveLog 保存发送日志到数据库
func (s *sVerifyCode) saveLog(ctx context.Context, target string, channel enums.VerifyCodeChannel, bizType enums.VerifyCodeBizType, code string, ip string, status enums.VerifyCodeSendStatus) error {
	_, err := dao.VerifyCodeLog.Ctx(ctx).Data(do.VerifyCodeLog{
		Target:    target,
		Channel:   string(channel),
		Code:      code,
		BizType:   string(bizType),
		Ip:        ip,
		Status:    int(status),
		CreatedAt: gtime.Now(),
	}).Insert()
	return err
}
