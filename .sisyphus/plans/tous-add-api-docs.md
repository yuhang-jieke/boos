# Tous Add API 文档生成计划

## TL;DR

> **任务**: 根据router目录下的代码，为 `127.0.0.1:8080/tous/add` 接口生成详细的README分析文档
> 
> **所需分析文件**:
> - `srv/api-getaway/router/router.go` - 路由定义
> - `srv/api-getaway/handler/server/server.go` - Handler实现
> - `srv/api-getaway/handler/request/server.go` - 请求结构体
> - `srv/proto/tou.proto` - gRPC协议定义
> - `srv/api-getaway/handler/server/server_test.go` - 测试用例
> - `srv/api-getaway/basic/inits/init.go` - gRPC初始化
> - `srv/api-getaway/basic/cmd/main.go` - 服务入口

> **交付文档**: `docs/tous-add-api-readme.md`
> **任务类型**: 文档生成 | **复杂度**: 简单 | **预计时间**: 15分钟

---

## 执行步骤

### 第1步：读取并分析源代码文件
**执行命令**:
```bash
# 读取所有相关代码文件
cat srv/api-getaway/router/router.go
cat srv/api-getaway/handler/server/server.go
cat srv/api-getaway/handler/request/server.go
cat srv/proto/tou.proto
cat srv/api-getaway/handler/server/server_test.go
cat srv/api-getaway/basic/inits/init.go
cat srv/api-getaway/basic/config/global.go
cat srv/api-getaway/basic/cmd/main.go
```

**分析要点**:
1. 接口URL和HTTP方法
2. 请求参数和结构体
3. 响应格式和状态码
4. 认证方式（JWT）
5. gRPC调用链路
6. 错误处理逻辑
7. 测试用例示例

---

### 第2步：生成README文档
**输出文件**: `docs/tous-add-api-readme.md`

**文档结构**:
```markdown
# Tous Add API 接口文档

## 接口概述
| 属性 | 说明 |
|------|------|
| 接口名称 | 添加Tous（发布内容） |
| HTTP方法 | POST |
| URL路径 | /tous/add |
| 完整端点 | http://127.0.0.1:8080/tous/add |
| 认证方式 | Bearer Token (JWT) |

## 架构流程
[流程图]

## 请求定义
- HTTP请求参数表
- 请求结构体（Go代码）
- gRPC Proto定义

## 响应定义
- 成功响应 (HTTP 200)
- 错误响应 (HTTP 400)

## 请求示例
- cURL示例
- JavaScript/Fetch示例

## 核心代码实现
- 路由注册代码
- Handler实现代码
- gRPC客户端初始化

## 相关文件清单
| 文件路径 | 说明 |

## 错误码说明
| Code | 说明 | 触发场景 |

## 认证说明
- JWT Token格式
- Payload示例

## 测试用例
- 测试代码示例

## 注意事项
```

**文档内容要求**:
1. 接口基础信息（方法、URL、认证）
2. 架构流程图（HTTP → Gin → Handler → gRPC → Backend）
3. 请求参数详细说明（含Go结构体和Proto定义）
4. 响应格式（成功和错误）
5. cURL和JavaScript请求示例
6. 核心代码片段（路由、Handler、gRPC初始化）
7. 完整文件清单
8. 错误码对照表
9. JWT认证说明（含解码示例）
10. 测试用例代码
11. 注意事项

---

### 第3步：验证文档完整性
**检查清单**:
- [ ] 文档已生成在 `docs/tous-add-api-readme.md`
- [ ] 包含接口概述表格
- [ ] 包含架构流程说明
- [ ] 包含请求参数详细说明
- [ ] 包含响应示例
- [ ] 包含cURL和JS示例代码
- [ ] 包含核心代码实现片段
- [ ] 包含相关文件清单
- [ ] 包含错误码说明
- [ ] 包含认证说明
- [ ] 包含测试用例
- [ ] 格式正确，Markdown渲染正常

---

## 关键信息提取

### 接口基本信息
```
HTTP方法: POST
URL路径: /tous/add
完整端点: http://127.0.0.1:8080/tous/add
认证: Bearer Token (JWT)
```

### 请求参数
```go
type ContentAdd struct {
    Title       string `form:"title"   binding:"required"`
    Content     string `form:"content"  binding:"required"`
    CateGoryId  int    `form:"cate_gory_id"  binding:"required"`
}
```

### 响应格式
- 成功: `{"code": 200, "msg": "发布成功"}`
- 参数错误: `{"code": 400, "msg": "参数不正确"}`
- 服务错误: `{"code": 400, "msg": "发布失败"}`

### 架构
- API Gateway: `127.0.0.1:8080` (Gin HTTP)
- gRPC Backend: `127.0.0.1:8081` (内部服务)

### 相关文件
```
srv/api-getaway/router/router.go
srv/api-getaway/handler/server/server.go
srv/api-getaway/handler/request/server.go
srv/api-getaway/basic/config/global.go
srv/api-getaway/basic/inits/init.go
srv/api-getaway/basic/cmd/main.go
srv/proto/tou.proto
srv/api-getaway/handler/server/server_test.go
```

---

## 成功标准

- [ ] README文档已生成在 `docs/tous-add-api-readme.md`
- [ ] 文档包含所有必需章节
- [ ] 代码示例可运行
- [ ] 格式正确，Markdown语法无误
- [ ] 包含完整的接口调用链路说明

---

*计划创建时间: 2025年*
*执行命令: `/start-work tous-add-api-docs`*
