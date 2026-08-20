# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

社区批量建档时，服务站编号只输入空格也能导入，之后批次按站点查不到，审计中的操作人也变成空白。请修正批量输入校验，保存整理后的有效站点编号并拒绝空值。生产修复完成后用现有测试验收，测试文件不要编辑。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-14
- 仓库地址：https://github.com/11DingKing/rider-rights-task-14.git
- parent SHA：67a542af5cf48acdaef9094e10e3141e6a7745e3

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-14.git bug-repro
cd bug-repro
git checkout --detach 67a542af5cf48acdaef9094e10e3141e6a7745e3
go test ./internal/domain -run "^TestBatchWindowRejectsBlankStationID$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run "^TestBatchWindowRejectsBlankStationID$" -count=1
--- FAIL: TestBatchWindowRejectsBlankStationID (0.00s)
    task14_test.go:7: blank service station id was accepted
FAIL
FAIL	riderguard/internal/domain	0.040s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run "^TestBatchWindowRejectsBlankStationID$" -count=1
--- FAIL: TestBatchWindowRejectsBlankStationID (0.00s)
    task14_test.go:7: blank service station id was accepted
FAIL
FAIL	riderguard/internal/domain	0.002s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，批量导入的服务站编号仅含空白时必须在处理行数据前返回校验错误；有效编号应去除首尾空格并用于批次和审计记录。定向验证、相关包测试和全量回归必须通过，不得删除、跳过或削弱测试。
