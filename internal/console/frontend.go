package console

const pageCameras = `
<section class="panel">
  <div class="toolbar">
    <input id="cam-name" placeholder="摄像头名称">
    <input id="cam-channel" placeholder="通道 ID">
    <button onclick="registerCamera()">注册摄像头</button>
    <button onclick="loadCameras()">刷新</button>
  </div>
  <table id="cameras">
    <thead><tr><th>名称</th><th>通道</th><th>状态</th><th>游标</th><th>最后心跳</th><th>操作</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`

const pagePlayback = `
<section class="panel">
  <div class="toolbar">
    <input id="pb-camera" placeholder="摄像头 ID">
    <input id="pb-from" placeholder="开始时间 RFC3339">
    <input id="pb-to" placeholder="结束时间 RFC3339">
    <button onclick="stitchPlayback()">拼接回放</button>
    <button onclick="openSession()">打开会话</button>
    <button onclick="stepSession()">步进</button>
  </div>
  <pre id="pb-output" class="mono"></pre>
</section>`

const pageAlarms = `
<section class="panel">
  <div class="toolbar">
    <input id="al-camera" placeholder="摄像头 ID">
    <input id="al-channel" placeholder="通道编码">
    <button onclick="raiseAlarm()">模拟触发告警</button>
    <button onclick="loadAlarms()">刷新</button>
  </div>
  <table id="alarms">
    <thead><tr><th>时间</th><th>通道</th><th>状态</th><th>抓图</th><th>操作</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`

const pageAudit = `
<section class="panel">
  <div class="toolbar">
    <button onclick="loadAudit()">刷新审计</button>
  </div>
  <table id="audit">
    <thead><tr><th>时间</th><th>类型</th><th>摄像头</th><th>详情</th></tr></thead>
    <tbody></tbody>
  </table>
</section>`
