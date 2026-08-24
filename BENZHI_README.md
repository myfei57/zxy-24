# VideoSentry 视频监控录像与告警留存平台

园区视频监控平台：多路摄像头持续采集，录像按时间切分为分片并落盘，
分片密封后登记索引；回放按时间窗查询索引并按顺序拼接；运动检测触发
告警并联动抓图；录像按留存策略到期清理；全链路事件留审计。

## 构建与运行

```bash
go build -mod=vendor ./...
./videosentry -addr :8080 -data ./data -demo
```

打开 http://localhost:8080/cameras 使用控制台。

## 数据目录

- `segments/` 录像分片与元数据
- `index/` 分片索引与写入游标
- `alarms/` 告警记录
- `snapshots/` 告警联动抓图
- `audit/` 事件审计日志
- `stats.json` 时长台账
- `cameras.json` / `ns.json` 摄像头与通道注册
