# tool

Golang 常用工具库，涵盖类型转换、哈希、压缩、ID 编码、敏感数据加密脱敏等常见场景。

[![Go Reference](https://pkg.go.dev/badge/github.com/CodeLineage/tool.svg)](https://pkg.go.dev/github.com/CodeLineage/tool)

## 安装

```bash
go get github.com/CodeLineage/tool
```

要求 Go 1.22 及以上。

> [!WARNING]
> 本库中所有内置的密钥、盐和字母表（`sensitive` 的加密密钥和索引密钥、`openid` 的字母表，以及文档和测试中的示例字母表）都是随机生成的，并且已经在源码中公开，**仅供演示和测试使用**。
> 在项目中使用时，请自行生成并通过 `sensitive.New`、`openid.New`、`shortid.New`、`shortlink.New` 传入，并妥善保管（例如放在密钥管理服务或配置中心，不要提交到代码仓库）。
> 密钥一旦用于线上就不能随意修改，否则已有数据或 ID 将无法解密、解码。
>
> 生成密钥可以用 `openssl rand -hex 32`；打乱字母表可以对字母表执行一次 `rand.Shuffle`，然后把结果固定下来。

## 包一览

| 包 | 说明 |
| --- | --- |
| `tool` | 类型转换、哈希、时间、随机数、协程 ID 等基础函数 |
| `tool/compress` | deflate / gzip / zlib / brotli 压缩与解压 |
| `tool/shortid` | 整数 ID 与定长短字符串互转（可逆混淆） |
| `tool/shortlink` | 分享短链：带签名的 ID 短码、随机 token |
| `tool/openid` | 基于 sqids 生成和解析用户 OpenID |
| `tool/sensitive` | 身份证、姓名、手机号、邮箱的加密、盲索引和脱敏 |
| `tool/ulog` | 基于 zap 的日志：包级函数、上下文字段、缓存日志 |

## 按场景选择

| 场景 | 使用 | 说明 |
| --- | --- | --- |
| 隐藏数据库自增 ID（URL、接口参数） | `shortid.Coder` | 只是混淆，字母表泄露即可解码，不能用于鉴权 |
| 公开内容的分享短链（文章、商品、活动页） | `shortlink.Coder` | 不用存映射表，带签名防伪造、防遍历；解析接口需限流 |
| 私密或有权限的链接（私密分享、邀请、重置密码） | `shortlink.Token` | 随机生成，需存库并设置过期/撤销；建议 22 位以上 |
| 给第三方应用下发用户标识 | `openid.Coder` | 同一用户在不同应用下 OpenID 不同，可解析回用户 |
| 存储身份证、手机号等个人敏感信息 | `sensitive.Cipher.Encrypt` / `Decrypt` | 随机加密，同一明文每次密文不同 |
| 按手机号、身份证等敏感字段查询 | `sensitive.Cipher.Index` | 存到带索引的列做等值查询，不可逆 |
| 页面展示敏感信息 | `sensitive.Mask*` | 只做展示，不能用来存储 |
| 文件校验、缓存 key、去重 | `tool.Md5` / `Sha1` / `Sha256` | 不要用来存密码，密码请使用 bcrypt / argon2 |
| 接口签名 | `tool.HmacHash` | 比较签名时用 `hmac.Equal`，避免时序攻击 |
| 抽奖、验证码、token 等安全相关随机数 | `crypto/rand` 或 `shortlink.Token` | `tool.Rand` 基于 `math/rand`，只适合非安全场景 |
| 调试日志中区分协程 | `tool.GoroutineID` | 解析栈信息，较慢，不要用于业务逻辑 |

## tool

```go
import "github.com/CodeLineage/tool"
```

### 类型转换

将 `interface{}`（如 JSON 解析结果）转换为具体类型，支持 `json.Number`、整型、浮点、字符串。

```go
n, err := tool.FormatInt("123")         // 123
f, err := tool.FormatFloat(json.Number("1.5"))
s, err := tool.FormatString(3.14)       // "3.14"

m, err := tool.FormatMapString(v)       // map[string]interface{}
list, err := tool.FormatArrayMap(v)     // []map[string]interface{}
```

| 函数 | 说明 |
| --- | --- |
| `FormatInt` / `FormatInt64` / `FormatFloat` / `FormatString` | 转换为基础类型 |
| `FormatMapString` / `FormatMapStringString` | 断言为 map |
| `FormatArrayString` / `FormatArrayInterface` / `FormatArrayMap` | 断言为切片 |
| `StringToBytes` / `BytesToString` | 零拷贝互转，返回值不可修改 |

### 哈希

```go
tool.Md5("hello")
tool.Sha1("hello")
tool.Sha256("hello")
tool.HmacHash(sha256.New, "key", "data")

sum, err := tool.Md5File("/path/to/file")
sum, err := tool.Sha1File("/path/to/file")
```

### 时间

```go
tool.TimeUnix()                          // 当前 Unix 时间戳
tool.DateTime("")                        // 默认格式 2006-01-02 15:04:05
t, err := tool.FormatStringToTime("", "2026-12-21 10:00:00") // 按本地时区解析
```

### 其他

```go
tool.Rand(1, 100)         // [1, 100] 范围内的随机整数
tool.MakeIntSlice(3, 4)   // 3 行 4 列的二维 int 切片
tool.GoroutineID()        // 当前协程 ID，仅建议用于调试
```

## compress

```go
import "github.com/CodeLineage/tool/compress"

data := []byte("hello world")

gz := compress.GzipEncode(data)
raw, err := compress.GzipDncode(gz)

zl := compress.ZlibEncode(data)
raw, err = compress.ZlibDncode(zl)

br := compress.BrotliEncode(data)
raw, err = compress.BrotliDncode(br)

fl, err := compress.FlateEncode(data, flate.BestCompression)
raw, err = compress.FlateDecode(fl)
```

需要指定压缩等级时，使用 `GzipLevelEncode`、`ZlibLevelEncode`、`BrotliLevelEncode`。

## shortid

把数据库自增 ID 等整数编码为定长、可逆的短字符串。它只是混淆而不是加密：知道字母表的人就能解码。

```go
import "github.com/CodeLineage/tool/shortid"

c := shortid.MustNew("MaEOTQwuIhd4BbmtYcivKAsJfZV9rjCUPNl12o7LSWX05Rg6DznH8pFGkex3yq", 5)

s, err := c.Encode(12345) // "OMxeA"
id, ok := c.Decode(s)     // 12345, true

c.MaxID()                 // 13845840，即长度 5 能编码的最大 ID
c.Encode(c.MaxID() + 1)   // 返回 shortid.ErrOutOfRange
```

注意：

- 只是混淆，不防遍历；用于分享短链请使用 `shortlink`。
- 上面示例中的字母表仅供演示，请自行生成一个打乱顺序的字母表作为“盐”。
- 字母表必须由不重复的 ASCII 字符组成。
- 字母表一旦用于线上就不能再修改，否则旧 ID 无法解码。
- 长度范围为 `[2, 255]`，能编码的最大 ID 由字母表大小和长度共同决定。

## shortlink

用于生成分享短链，提供两种方式：

| | `Coder`（签名 ID 短码） | `Token`（随机 token） |
| --- | --- | --- |
| 格式 | `shortid(id)` + HMAC 签名 | 纯随机字符串 |
| 是否存库 | 不需要，解码即得 ID | 需要，token 与目标一起存储 |
| 防伪造/遍历 | 依赖签名长度，解析接口需限流 | 随机空间足够大，无法猜测 |
| 单条撤销、过期 | 需业务自行记录 | 删除或标记记录即可 |
| 适用 | 公开内容分享 | 私密、有权限的链接 |

```go
import "github.com/CodeLineage/tool/shortlink"

// alphabet, key: generate your own and keep them private
c, err := shortlink.New(alphabet, 6, 4, key) // 6-char ID + 4-char signature

code, err := c.Encode(12345) // e.g. "OMxeAhyhjN", fixed length c.Length() = 10
id, ok := c.Decode(code)     // 12345, true; tampered or forged codes return false

token, err := shortlink.Token(22) // ~131 bits random, store it with the target
```

注意：

- 字母表只能包含 URL 安全字符 `[A-Za-z0-9-._~]` 且不能重复，`key` 至少 32 字节，签名长度范围 `[2, 8]`。
- 签名每多 1 位，暴力猜测的难度就乘以字母表长度。以 62 个字符为例，4 位签名每条链接大约要猜 1480 万次，所以解析接口一定要限流。
- 签名 ID 短码只能证明“这个短码是我们签发的”，不能按条撤销；需要撤销或过期时，请在业务层记录，或者改用 `Token`。
- 字母表、ID 长度、签名长度和 `key` 一旦上线就不能修改，否则已发出的短链全部失效。

## openid

为“用户 + 应用”生成 40 位定长 OpenID，格式为 `"wxu" + 序列字符 + sqids(...)`。

```go
import "github.com/CodeLineage/tool/openid"

oid := openid.GetOpenID(cpID, passportID, appUserID)

cpID, passportID, appUserID := openid.ParseOpenID(oid) // 非法时全部返回 0

openid.VerifyOpenID(oid, passportID, appUserID) // 校验是否属于该用户
openid.VerifyOpenIDAndCPID(oid, cpID)           // 校验是否属于该应用
```

包级函数使用内置的字母表，它们已在源码中公开，仅适合测试和演示。生产环境请自行生成字母表，并通过 `New` 创建实例：

```go
c, err := openid.New(
	[]string{alphabet0, alphabet1, alphabet2, alphabet3}, // each is a permutation of openid.Charset
	seqChars, // unique ASCII chars, len >= len(alphabets)
)

oid := c.GetOpenID(cpID, passportID, appUserID)
cpID, passportID, appUserID := c.ParseOpenID(oid)
```

注意：

- 字母表数量必须是 2 的幂且不超过 64，每个字母表都必须是 `openid.Charset` 的一个排列。
- 字母表就是“盐”，修改任何一个、或调整顺序、或修改 `seqChars`，都会导致历史 OpenID 全部失效。

## sensitive

对身份证号、姓名、手机号、邮箱等个人敏感数据进行加密、建立盲索引和脱敏展示。

- 加密：AES-256-GCM，密文中带有密钥 ID，支持密钥轮换；数据类型作为附加数据参与认证，不同类型的密文不能互相解密。
- 盲索引：基于 HMAC-SHA256，结果固定，可存入带索引的列用于等值查询（如按手机号查用户）。
- 规范化：加密和建索引前会自动规范化，例如去除首尾空格、身份证 `x` 转大写、邮箱转小写、手机号去掉空格和 `-`。

```go
import "github.com/CodeLineage/tool/sensitive"

// Encrypt and decrypt
ct, err := sensitive.Encrypt(sensitive.KindPhone, "13812345678")
pt, err := sensitive.Decrypt(sensitive.KindPhone, ct)

// Blind index for equality lookups
idx := sensitive.Index(sensitive.KindPhone, "138-1234-5678")

// Mask for display
sensitive.MaskIDCard("110101199003071234") // 110***********1234
sensitive.MaskName("张三丰")                // 张*丰
sensitive.MaskPhone("13812345678")         // 138****5678
sensitive.MaskEmail("zhangsan@example.com") // z***@example.com
```

### 生产环境使用自定义密钥

包级函数使用的是内置默认密钥，仅适合测试和演示。生产环境应从密钥管理服务加载密钥，并通过 `New` 创建实例：

```go
c, err := sensitive.New(
	map[byte][]byte{
		1: oldKey, // 32 bytes, kept for decrypting old data
		2: newKey, // 32 bytes
	},
	2,        // current key id used for encryption
	indexKey, // >= 32 bytes, independent of encryption keys
)

ct, err := c.Encrypt(sensitive.KindIDCard, "110101199003071234")

// Re-encrypt data still using an old key
if c.NeedRotate(ct) {
	pt, _ := c.Decrypt(sensitive.KindIDCard, ct)
	ct, _ = c.Encrypt(sensitive.KindIDCard, pt)
}
```

注意：删除或修改某个密钥后，用它加密的数据将无法解密；修改 `indexKey` 会导致已有盲索引全部失效。

## ulog

基于 [zap](https://github.com/uber-go/zap) 的日志封装。默认使用 zap 生产配置（JSON），输出到 stderr，时间格式为 `2006-01-02 15:04:05.000`。所有函数都可以并发调用。

每个级别（Debug / Info / Warn / Error / DPanic / Panic / Fatal）都有以下几种写法：

| 函数 | 说明 |
| --- | --- |
| `Info(args...)` | 类似 `fmt.Sprint` |
| `Infof(template, args...)` | 类似 `fmt.Sprintf` |
| `Infow(msg, "k", v, ...)` | 键值对 |
| `Infov(msg, ulog.String(...))` | 强类型字段，性能最好 |
| `InfoCtx` / `InfoCtxf` / `InfoCtxw` / `InfoCtxv` | 同上，并带上 ctx 中保存的字段 |

```go
import "github.com/CodeLineage/tool/ulog"

defer ulog.Sync()

ulog.Info("service started")
ulog.Infow("user login", "user_id", "u-1001")
ulog.Infov("request done", ulog.String("path", "/api"), ulog.Err(err))

// Fields stored in ctx are attached to every *Ctx log
ctx := ulog.WithContext(ctx, ulog.String("trace_id", "t-001"))
ulog.InfoCtx(ctx, "request begin")
ulog.ContextLogger(ctx).Info("same fields, as *zap.Logger")

// Buffer collects several steps into one entry
buf := ulog.NewBufferf("job %d", 1024)
buf.AppendWithTime("step 1 done")
buf.Info().Output()
```

配置：

```go
ulog.SetDevelopmentMode()          // console format, easier to read locally
ulog.SetOutputPath("/var/log/app.log")
ulog.SetLevel(-1)                  // Debug: -1, Info: 0, Warn: 1, Error: 2

cfg := ulog.GetConfig()            // custom zap.Config
cfg.EncoderConfig.TimeKey = "time"
ulog.SetConfig(cfg)

ulog.SetLogger(zapLogger)          // use your own *zap.Logger
ctx = ulog.WithLogger(ctx, zapLogger) // only for *Ctx logs of this ctx
```

注意：

- 字段函数 `ulog.String`、`ulog.Int64` 等与 zap 一致；因 `Error` 已被占用，`zap.Error` 对应 `ulog.Err`。
- `SetOutputPath`、`SetDevelopmentMode` 等会重建 logger，建议在启动阶段调用；已创建的 ctx 会自动跟随新的全局 logger。
- `SetLogger` 传入的 logger 按原样使用，之后 `SetLevel`、`SetOutputPath` 对它无效，需要在 logger 自身上配置。

## 测试

```bash
go test ./...
```

## License

[Apache License 2.0](LICENSE)
