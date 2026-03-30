# infra 模块
负责 AI 基础设施接入的模块，位于业务层和具体模型厂商之间
1. 对上提供统一能力接口，屏蔽不同厂商协议差异。
2. 对下适配多种模型提供方，包括聊天、Embedding、Rerank。
3. 在运行期完成模型路由、故障转移、熔断与流式输出控制。

> chat embedding rerank 这三个与大模型直接相关的模块结构都相似

## chat
负责 chat 和 stream chat

## embedding
负责单条和批量向量化

## rerank
负责检索结果精排


## config


## token
