# ragent
## 一期目标
实现会话功能
### 一期基础建设
日志系统
## 二期目标
实现RAG功能
## 三期目标
完善系统 限流 容错 等

里程碑 1
实现非 RAG 的会话闭环

模块
配置加载
日志系统
HTTP 服务
MySQL 持久层
会话 domain
消息 domain
单一 LLM provider 接入
交付物
Go 工程骨架
可启动服务
会话创建/查询/删除
消息发送/查询
调用 LLM 生成回答
会话和消息落库
接口建议
POST /chat
GET /conversations
GET /conversations/{id}/messages
DELETE /conversations/{id}
暂不做
SSE
停止生成
记忆压缩
RAG
向量库
MCP
限流/熔断
里程碑 2
实现 RAG 最小闭环

模块
chunk
embedding
向量存储
检索
基础知识库管理
交付物
文本切块能力
单一 embedding provider
Milvus 写入和检索
检索结果拼接到 prompt
一个最小知识库导入流程
能力边界
先只支持文本或 markdown
先只支持单知识库检索
先不做 rerank
先不做复杂 pipeline
里程碑 3
补齐稳定性和高级能力

模块
SSE 流式输出
停止生成
限流
熔断/降级/重试
多模型路由
rerank
记忆压缩
MCP
trace
后台任务调度
交付物
流式聊天
基础容错
可取消任务
简单监控与追踪
更完整的 RAG 链路
建议的实际开发顺序

搭 Go 项目骨架
做 MySQL 和会话/消息表
接一个 LLM provider
跑通非 RAG 会话
做 chunk + embedding
接 Milvus
跑通最小 RAG
最后再补 SSE、限流、容错
第一周最小任务

初始化 Go 项目结构
定义 conversation 和 message 模型
建 repository/service/handler 三层
接一个最简单的 chat client
跑通一次“发消息 -> 返回答复 -> 落库”