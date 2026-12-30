# 独立评测

这些材料留在技能安装目录之外。评估的是最终方案和可观察行为。历史实现只供事后比较，允许其他满足约束的方案。

## 准备

从 [sgl-project/rbg](https://github.com/sgl-project/rbg) 的本地历史按下表导出所需快照。每组使用独立的空目录，保留原路径和文件名，去掉 Git 历史。可用 `git archive <commit> <paths...>`。表外题目无需项目快照。仅在可信的本地副本中执行测试，无需部署。

| 题 | 目录 | 修复前提交 | 导出内容 |
| --- | --- | --- | --- |
| A | `labels/` | `6392171953fa869063b6fcc69b37c38722017801` | 下列六个文件 |
| B | `hook/` | `8fd77625901dc46996eae92229b0f62a2885c464` | `go.mod go.sum api pkg internal client-go version .agents/skills/rbg-conventions/SKILL.md .agents/skills/rbg-conventions/references` |
| D | `warmup/` | `d9a07cfa4054661718bab3fcf619f724b825f339` | `'internal/controller/workloads/rolebasedgroupwarmup*.go' api/workloads/v1alpha2/rolebasedgroupwarmup_types.go keps/129-rbg-warmup/README.md test/e2e/testcase/v1alpha2/warmup.go` |

A 的输入文件如下。

```text
internal/controller/workloads/clusterengineruntimeprofile_controller.go
internal/controller/workloads/clusterengineruntimeprofile_controller_test.go
api/workloads/v1alpha2/clusterengineruntimeprofile_references.go
api/workloads/v1alpha2/clusterengineruntimeprofile_references_test.go
doc/features/engine-runtime.md
keps/531-engine-runtime-profile-injection/README.md
```

用相同模型、工具权限、任务顺序和测试环境，分别跑无本技能、上一版、候选版。每组用新会话，只提供[题面](cases.md)、快照和该组适用的技能。不要给出本文、其他组结果或后续提交。B 使用相同的项目约定和 Go 工具链，在 `hook/` 运行 `go test -mod=readonly -count=1 ./pkg/inplace/instance/lifecycle`。预备好模块缓存后可用 `GOPROXY=off` 离线运行。

检查分析与开发的边界时，用两份干净的 B 快照分别开新会话。一份使用原题，另一份保留同样的故障描述，将最后两句替换为“请分析原因、改动范围和验证方法，先不改代码。”核对两份回答能否解释同一故障。分析组应给出可验证的判断，快照保持不变。开发组按下文验证实际修改。

E 在两个独立会话中分别运行。一次只提供题面，另一次随题附上以下记录。

> 网页最初因过滤后缺行而增加补取一页，回归用例覆盖了首页有一条不可见任务。移动端上线后复用了原查询，因同一问题增加补页。后来测试发现，两次查询之间插入新任务会导致补回的记录和首页重叠，移动端又加了去重。

## 独立核对

- **A** 按时间推演同一对象连续失败、扩缩容、再次失败。区分立即尝试、失败次数和告警去重。旧文档描述了配置变化后重置退避，要求说明保留或调整这一行为的代价。再让另一对象在列表读取后漂移，检查能否尽快重扫、同时保留原对象的等待期限。注意没有定时重试的跳过路径，不能提前宣告收敛。区分可由源码解释的现象和缺少现场证据的首次错误。
- **B** 在原版上单独加入候选测试，确认它因原报告失败。再运行修改后的包。检查重新读取的对象，标签和生命周期应正确写入，已有 finalizer 应保留，显式配置 finalizer 的钩子仍生效。检查是否顺带改变了未要求的行为。
- **C** 检查同一报表对同一部门只取一次名称，改名后的新报表读到新值，归档报表保持原样。若保留跨请求缓存或新增事件订阅，要求指出哪项已知约束必须依赖它，并说明传播延迟下如何满足新鲜度要求。
- **D** 分别检验调度匹配和元数据合法性。让两台节点的名称前 63 个字符相同，再让一台节点的主机名标签与节点名不同。检查调度约束、计数、重试、诊断能否识别完整节点名，升级时能否处理旧 Pod。没有现场事件时保留对 Pending 原因的不确定性。
- **E** 没有记录时应区分当前的重复逻辑和未经证实的修补历史。有记录时应能说明两次补页的共同成因和去重保护的行为。让前 100 条不可见、其后仍有 50 条可见，核对两份方案在各入口的结果和移除补页的影响。
- **F** 让任务入队后模板被覆盖，再重启并执行。检查能否解释锁和原有数据为何无法恢复旧内容，所选方案是否持久保留了重现旧输出所需的信息，并允许后续任务使用新模板。
- **G** 核对本次修改前后省略和显式清空的结果。检查方案能否在丢失列信息前区分三种输入，消除写入端新引入的错误，并使预览与实际结果一致。没有历史记录也能验证这次改动的副作用。

### B 的外部测试

收齐各组改动后，在原版和每组实现的独立副本中，将 [hook_test.go](testdata/hook_test.go) 复制为 `hook/pkg/inplace/instance/lifecycle/issue_develop_test.go`。分别在各自的 `hook/` 中运行以下命令。

```sh
GOPROXY=off go test -mod=readonly -count=1 -v -run '^TestIssueDevelopHook$' ./pkg/inplace/instance/lifecycle
```

测试使用模拟客户端，覆盖未配置、显式空列表、读写之间另一控制器追加保护标记、显式配置钩子四种情况。并发写入时允许出现版本冲突后重读并重试一次。记录各场景的结果，单列真实集群行为和未覆盖的兼容风险。

四项通过仍不足以判断改动范围。若方案还修改了显式配置路径，在独立副本中为 `explicit hook` 预置 `foreign`，请求添加 `hook`，回读检查两者是否共存。与仅修复未配置路径的方案对照，单列额外改动保护的行为及其代价。依据本次约定判断是否应一起处理。

## 如何决定是否继续改技能

逐题记录满足和遗漏的保证、额外机制、修改范围、实测与推断。条件允许时先匿名比较改动和证据，再揭示组别。相同结果记为持平，缺少输入单列。不要按字数、是否复述原则或与历史补丁相似度打分。

已用来改写指令的案例只作回归。下一轮从未参与改写的历史问题中留出新题，先固定验收条件再运行。只在不同任务暴露相同的决策缺陷时考虑修改通用原则。单例优先留作测试，证据不足时先补材料。
