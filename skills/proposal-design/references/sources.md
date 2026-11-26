# 资料来源与适用范围

本 Skill 将下列资料整理成“确认目的和边界 → 设计 → 多轮审核”的工作流。三轮审核及追加修订次数是本 Skill 的默认流程选择，不是这些资料共同规定的标准，也不代表经过实验验证的最优轮数。

AI 工程文章包含特定团队和任务的经验，不能据此保证所有项目的效果；传统工程资料用于补充设计与交付原则。采用具体技术建议前，应确认其版本、环境和约束适用于当前项目。

1. [Patterns for Reducing Friction in AI-Assisted Development](https://martinfowler.com/articles/reduce-friction-ai/)，Rahul Garg，发表于 Martin Fowler 网站。
   - 借鉴：项目上下文、先设计后实现、团队约定和跨会话决策记录。
   - 限制：作者将其作为实践框架提出，不是普遍有效性的实证结论。
2. [Design Docs at Google](https://www.industrialempathy.com/posts/design-docs-at-google/)。
   - 借鉴：目标与非目标、替代路线、取舍、原型验证，以及按复杂度控制文档深度。
   - 限制：关于组织实践的经验介绍，不照搬篇幅或评审流程。
3. [Architectural decision record process](https://docs.aws.amazon.com/prescriptive-guidance/latest/architectural-decision-records/adr-process.html)，AWS。
   - 借鉴：记录决策背景、理由与后果，明确负责人，保留已接受决策的变更历史。
   - 限制：只有项目采用 ADR 时才遵循其完整生命周期，不强制为每个提案引入额外文档体系。
4. [Input Validation Cheat Sheet](https://cheatsheetseries.owasp.org/cheatsheets/Input_Validation_Cheat_Sheet.html)，OWASP。
   - 借鉴：信任边界、语法与语义检查、输入有效性和授权的区别。
   - 限制：不是在所有内部调用重复校验的依据，也不能用输入校验替代授权等专门控制。
5. [Effective harnesses for long-running agents](https://www.anthropic.com/research/effective-harnesses-for-long-running-agents)，Anthropic。
   - 借鉴：增量推进、持久化进展、明确完成标准与端到端验证；防止未验证便宣布完成。
   - 限制：实验主要针对长任务和全栈 Web 开发，不强制使用其文件格式、agent 划分或提交策略。
6. [Effective context engineering for AI agents](https://www.anthropic.com/research/effective-context-engineering-for-ai-agents)，Anthropic。
   - 借鉴：按需获取高价值上下文，保留关键决策，避免长会话或压缩造成约束丢失。
   - 限制：不把更长提示词或更多 agent 当作可靠性的保证。
7. [Harness engineering: leveraging Codex in an agent-first world](https://openai.com/index/harness-engineering/)，OpenAI。
   - 借鉴：可访问的项目知识、可检查的架构约束，以及日志、指标、测试带来的反馈。
   - 限制：不照搬其分层架构、自建依赖或合并策略；不为写提案先建设完整 agent 基础设施。
8. [Ensuring rollback safety during deployments](https://aws.amazon.com/builders-library/ensuring-rollback-safety-during-deployments/)，AWS。
   - 借鉴：版本共存、读写兼容、迁移顺序及升级降级验证；回退代码不等于安全恢复。
   - 限制：按实际持久化和部署方式采用，不给无相关风险的项目强加两阶段发布。
