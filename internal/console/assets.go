package console

import "net/http"

const styleCSS = `
* { box-sizing: border-box; }
body { margin: 0; font-family: "Microsoft YaHei", sans-serif; background: #f4f6f8; color: #1f2933; }
.topbar { display: flex; justify-content: space-between; align-items: center; background: #102a43; color: #fff; padding: 0.7rem 1.2rem; }
.topbar .brand { font-weight: 600; }
.topbar nav a { color: #d9e2ec; margin-left: 1rem; text-decoration: none; }
.topbar nav a:hover { color: #fff; }
main { max-width: 1100px; margin: 1.5rem auto; padding: 0 1rem; }
h1 { font-size: 1.3rem; }
.panel { background: #fff; border-radius: 8px; padding: 1rem; box-shadow: 0 1px 3px rgba(15,23,42,0.12); }
.toolbar { display: flex; gap: 0.5rem; flex-wrap: wrap; margin-bottom: 1rem; }
input, button { padding: 0.4rem 0.6rem; border: 1px solid #bcccdc; border-radius: 6px; font-size: 0.9rem; }
button { background: #2680c2; color: #fff; border-color: #2680c2; cursor: pointer; }
button:hover { background: #18619c; }
table { width: 100%; border-collapse: collapse; font-size: 0.9rem; }
th, td { text-align: left; padding: 0.45rem 0.5rem; border-bottom: 1px solid #e4e7eb; }
th { background: #f0f4f8; }
.mono { font-family: Consolas, monospace; font-size: 0.8rem; white-space: pre-wrap; background: #f8fafc; padding: 0.8rem; border-radius: 6px; }
.badge { padding: 0.15rem 0.45rem; border-radius: 10px; font-size: 0.75rem; }
.badge.on { background: #e3f8e8; color: #187a2f; }
.badge.off { background: #fdeaea; color: #b42318; }
.badge.warn { background: #fff3d6; color: #9a5b00; }
`

const appJS = `
async function api(path, options) {
  const res = await fetch(path, options);
  const text = await res.text();
  let body = null;
  try { body = text ? JSON.parse(text) : null; } catch (_) { body = text; }
  if (!res.ok) { throw new Error((body && body.error) || res.status); }
  return body;
}
async function loadCameras() {
  const data = await api('/api/cameras');
  const rows = (data.cameras || []).map(function (c) {
    const badge = c.state === 'recording' ? 'on' : (c.state === 'online' ? 'warn' : 'off');
    return '<tr><td>' + c.name + '</td><td>' + c.channel_id + '</td>' +
      '<td><span class="badge ' + badge + '">' + c.state + '</span></td>' +
      '<td>' + c.cursor + '</td><td>' + (c.last_heartbeat || '-') + '</td>' +
      '<td><button onclick="heartbeat(\'' + c.id + '\')">心跳</button> ' +
      '<button onclick="reconnect(\'' + c.id + '\')">重连</button></td></tr>';
  }).join('');
  document.querySelector('#cameras tbody').innerHTML = rows;
}
async function registerCamera() {
  const name = document.querySelector('#cam-name').value;
  const channel = document.querySelector('#cam-channel').value;
  await api('/api/cameras', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ name, channel_id: channel }) });
  await loadCameras();
}
async function heartbeat(id) { await api('/api/cameras/' + id + '/heartbeat', { method: 'POST' }); await loadCameras(); }
async function reconnect(id) { await api('/api/cameras/' + id + '/reconnect', { method: 'POST' }); await loadCameras(); }
async function stitchPlayback() {
  const camera = document.querySelector('#pb-camera').value;
  const from = document.querySelector('#pb-from').value;
  const to = document.querySelector('#pb-to').value;
  const data = await api('/api/playback/' + camera + '/stitch?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to));
  document.querySelector('#pb-output').textContent = JSON.stringify({ segments: data.segments, gaps: data.gaps, bytes: (data.frames ? data.frames.length : 0) }, null, 2);
}
let activeSession = null;
async function openSession() {
  const camera = document.querySelector('#pb-camera').value;
  const data = await api('/api/playback/' + camera + '/open', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}' });
  activeSession = data.id;
  document.querySelector('#pb-output').textContent = 'session ' + data.id + ' position ' + data.position;
}
async function stepSession() {
  if (!activeSession) { document.querySelector('#pb-output').textContent = 'open a session first'; return; }
  const camera = document.querySelector('#pb-camera').value;
  const data = await api('/api/playback/' + camera + '/step', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ session_id: activeSession }) });
  document.querySelector('#pb-output').textContent = JSON.stringify(data, null, 2);
}
async function loadAlarms() {
  const data = await api('/api/alarms');
  const rows = (data.alarms || []).map(function (a) {
    return '<tr><td>' + a.triggered_at + '</td><td>' + a.channel_code + '</td>' +
      '<td>' + a.state + '</td><td>' + (a.snapshot_id ? '已抓图' : '无图') + '</td>' +
      '<td><button onclick="ack(\'' + a.id + '\')">确认</button></td></tr>';
  }).join('');
  document.querySelector('#alarms tbody').innerHTML = rows;
}
async function raiseAlarm() {
  const camera = document.querySelector('#al-camera').value;
  const channel = document.querySelector('#al-channel').value;
  await api('/api/alarms', { method: 'POST', headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ camera_id: camera, channel_code: channel }) });
  await loadAlarms();
}
async function ack(id) { await api('/api/alarms/' + id + '/ack', { method: 'POST' }); await loadAlarms(); }
async function loadAudit() {
  const data = await api('/api/audit?limit=100');
  const rows = (data.events || []).map(function (e) {
    return '<tr><td>' + e.at + '</td><td>' + e.type + '</td><td>' + (e.camera_id || '-') + '</td><td>' + e.detail + '</td></tr>';
  }).join('');
  document.querySelector('#audit tbody').innerHTML = rows;
}
document.addEventListener('DOMContentLoaded', () => {
  if (document.querySelector('#cameras')) loadCameras();
  if (document.querySelector('#alarms')) loadAlarms();
  if (document.querySelector('#audit')) loadAudit();
});
`

func (s *Server) handleStyle(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/css; charset=utf-8")
	_, _ = w.Write([]byte(styleCSS))
}

func (s *Server) handleAppJS(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
	_, _ = w.Write([]byte(appJS))
}
