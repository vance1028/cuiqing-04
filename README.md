# cuiqing - 蚕种冷藏催青工作台

`cuiqing` 管理一个蚕种场的冷藏与催青流程。蚕种以「批」入库，先放进冷库压住发育；
一部分批要过盐酸浴（浸酸）；随后进催青室，按十一天的升温日程走，明 18 小时暗 6
小时，直到卵转青、孵化。工作台跟踪每批的冷藏账、把批分装进蚕种框、读各房间的温湿
度传感器，并统计孵化率。

纯 Go，只用标准库，无第三方依赖。既有命令行也有 HTTP 接口。

## 构建与运行

```sh
go build ./...
go vet ./...
go test ./...

go run ./cmd/cuiqing overview
go run ./cmd/cuiqing serve -addr 127.0.0.1:8800
```

## 子命令

| 子命令 | 作用 |
| --- | --- |
| `overview` | 全站一屏 |
| `lots` | 每批一行 |
| `rooms` | 各房间的装框占用 |
| `cards` | 每批的蚕种卡 |
| `chill` | 每批的冷藏结论 |
| `schedule` | 催青日程（含两天预备期） |
| `light -hour <n>` | 某小时的明暗，`<n>` 可为负数（预备期） |
| `layout -room <id>` | 某房间的装框方案 |
| `climate` | 读一遍所有房间的传感器 |
| `sweep` | 巡检所有房间 |
| `hatch` / `bands` / `worst` | 孵化率、等级、低于优等的批 |
| `varieties` / `states` | 按品种、按状态统计 |
| `serve -addr <addr>` | 启动 HTTP 服务 |
| `version` / `help` | 版本与帮助 |

## HTTP 路由

只读：

| 方法 | 路径 |
| --- | --- |
| GET | `/healthz` |
| GET | `/api/lots`（`?state=` `?room_id=` `?variety=` `?acided=yes\|no`） |
| GET | `/api/lots/{id}`、`/card`、`/chill`、`/hatch` |
| GET | `/api/rooms`（`?kind=` `?sensor=`） |
| GET | `/api/rooms/{id}`、`/layout`、`/reading`、`/readings` |
| GET | `/api/schedule`、`/api/schedule/{day}`、`/api/light/{hour}` |
| GET | `/api/report/overview` `lots` `cards` `baths` `chill` `rooms` `hatch` `bands` `varieties` `states` `worst` `climate` `sweep` |

写入（需要 `X-Keeper` 头）：

| 方法 | 路径 | 作用 |
| --- | --- | --- |
| POST | `/api/lots/{id}/state` | 改批的状态 |
| POST | `/api/lots/{id}/chill` | 记冷藏天数与温度 |
| POST | `/api/lots/{id}/acid` | 记或清除浸酸记录 |
| POST | `/api/lots/{id}/room` | 把批挪进某房间 |
| POST | `/api/lots/{id}/day` | 改催青日 |
| POST | `/api/report/sweep` | 巡检一轮 |

`X-Keeper` 只用于记账，不是身份验证；缺失时返回 401 与 `NO_KEEPER`。

```sh
curl -s localhost:8800/api/report/overview
curl -s localhost:8800/api/schedule/-1
curl -s localhost:8800/api/light/-3
curl -s -X POST localhost:8800/api/lots/CQ-0001/acid \
  -H 'X-Keeper: 催青室甲' -H 'Content-Type: application/json' \
  -d '{"minutes":5,"gravity":1075,"temp_deci":460}'
```

## 包结构

| 包 | 职责 |
| --- | --- |
| `internal/errs` | 错误码、哨兵错误、`Wrap` / `CodeOf` / `Deepest` |
| `internal/model` | 蚕种批、浸酸、冷藏、房间、读数、日程阶段等领域类型 |
| `internal/store` | 内存仓储，按标识符排序返回，读写都是拷贝 |
| `internal/chill` | 判定冷藏是否合格：不足、超期、越温 |
| `internal/force` | 催青日程：温湿度目标、明暗周期、上架层数 |
| `internal/probe` | 读传感器，可重试；失败时带上两次尝试 |
| `internal/place` | 把房间里的批切分装进蚕种框 |
| `internal/card` | 蚕种卡：把批、浸酸、冷藏、催青、孵化拼成一张 |
| `internal/sweep` | 并发巡检所有房间 |
| `internal/hatch` | 孵化率统计与分级 |
| `internal/report` | 汇总成总览与各报表 |
| `internal/api` | HTTP 路由与视图 |
| `internal/seed` | 演示数据集 |
| `cmd/cuiqing` | 进程入口 |

## 演示数据集

10 批蚕种（CQ-0001..CQ-0010，3 个品种，208 张，520 万卵，4 批浸酸）与 6 个房间
（2 个冷库、4 个催青室，共 136 个框位）。其中：CQ-0002 冷藏不足、CQ-0007 冷藏超
期、CQ-0008 冷藏越温且已淘汰；CQ-C1 与 CQ-C2 的传感器要读第二次才应答，CQ-C2 温
度越限，CQ-F2 湿度越限，CQ-F3 传感器失联，CQ-F4 空置。

## 容器

```sh
docker build --platform linux/amd64 --target verify -t cuiqing-verify .
docker build --platform linux/amd64 --target runtime -t cuiqing .
docker run --rm cuiqing overview
docker run --rm -p 8800:8800 cuiqing serve -addr 0.0.0.0:8800
```

`verify` 阶段跑 `gofmt` 检查、`go vet ./...` 与 `go test ./...`；`runtime` 阶段是
一个 `scratch` 镜像，只有静态链接的二进制，以非 root 身份运行。
