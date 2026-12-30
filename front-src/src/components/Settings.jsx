import React, { useState, useEffect, useCallback } from 'react'
import { KeyRound, MonitorSmartphone, Play, Square, RotateCcw, ScrollText, Plus, Trash2, RefreshCw } from 'lucide-react'
import apiClient from '../api/client.js'

const card = "bg-white dark:bg-gray-800 rounded-2xl shadow-sm border border-gray-200 dark:border-gray-700 p-5"
const input = "w-full px-3 py-2 rounded-lg border border-gray-300 dark:border-gray-600 bg-white dark:bg-gray-700 text-gray-900 dark:text-white text-sm"
const btn = "px-4 py-2 rounded-lg bg-primary-600 hover:bg-primary-700 text-white text-sm font-medium disabled:opacity-50"

export function Settings() {
  const [oldKey, setOldKey] = useState('')
  const [newKey, setNewKey] = useState('')
  const [msg, setMsg] = useState('')
  const [hosts, setHosts] = useState([])
  const [host, setHost] = useState('local')
  const [containers, setContainers] = useState([])
  const [logs, setLogs] = useState('')
  const [newName, setNewName] = useState('')
  const [newAddr, setNewAddr] = useState('')

  const loadHosts = useCallback(async () => {
    try { const r = await apiClient.get('/api/hosts'); setHosts(r.data.data || []) } catch {}
  }, [])
  const loadContainers = useCallback(async (h) => {
    if (h === 'local') { setContainers([]); return }
    try { const r = await apiClient.get(`/api/hosts/${h}/containers`); setContainers(r.data.data || []) } catch (e) { setMsg('远程容器加载失败: ' + (e.response?.data?.msg || e.message)) }
  }, [])
  useEffect(() => { loadHosts() }, [loadHosts])
  useEffect(() => { loadContainers(host) }, [host, loadContainers])

  const changePwd = async () => {
    try {
      const r = await apiClient.post('/api/auth/changePassword', { oldKey, newKey })
      if (r.data.code === 200) { setMsg('密码已修改，请重新登录'); localStorage.removeItem('docker_copilot_token'); setTimeout(() => window.dispatchEvent(new CustomEvent('authChange', { detail: { authenticated: false } })), 800) }
      else setMsg(r.data.msg || '修改失败')
    } catch (e) { setMsg(e.response?.data?.msg || '修改失败') }
  }
  const addHost = async () => {
    try { const r = await apiClient.post('/api/hosts', { name: newName, host: newAddr }); setMsg(r.data.msg); loadHosts() }
    catch (e) { setMsg(e.response?.data?.msg || '添加失败') }
  }
  const delHost = async (name) => { await apiClient.delete(`/api/hosts/${name}`); if (host === name) setHost('local'); loadHosts() }
  const act = async (id, a) => { await apiClient.post(`/api/hosts/${host}/container/${id}/${a}`); loadContainers(host) }
  const showLogs = async (id) => { const r = await apiClient.get(`/api/hosts/${host}/container/${id}/logs`); setLogs(typeof r.data.data === 'string' ? r.data.data : JSON.stringify(r.data.data)) }

  return (
    <div className="space-y-6 max-w-4xl">
      <h2 className="text-xl font-bold text-gray-900 dark:text-white">设置</h2>
      {msg && <div className="px-4 py-2 rounded-lg bg-blue-50 dark:bg-blue-900/30 text-blue-700 dark:text-blue-300 text-sm">{msg}</div>}

      <div className={card}>
        <h3 className="flex items-center gap-2 font-semibold text-gray-900 dark:text-white mb-4"><KeyRound className="h-5 w-5" />修改密码</h3>
        <div className="grid sm:grid-cols-2 gap-3">
          <input type="password" placeholder="旧密码" value={oldKey} onChange={e => setOldKey(e.target.value)} className={input} />
          <input type="password" placeholder="新密码（>8位，非纯数字）" value={newKey} onChange={e => setNewKey(e.target.value)} className={input} />
        </div>
        <button onClick={changePwd} className={`${btn} mt-4`}>确认修改</button>
      </div>

      <div className={card}>
        <h3 className="flex items-center gap-2 font-semibold text-gray-900 dark:text-white mb-4"><MonitorSmartphone className="h-5 w-5" />远程主机</h3>
        <div className="flex flex-wrap gap-2 mb-4">
          <button onClick={() => setHost('local')} className={`px-3 py-1.5 rounded-full text-sm ${host === 'local' ? 'bg-primary-600 text-white' : 'bg-gray-100 dark:bg-gray-700 text-gray-700 dark:text-gray-300'}`}>本机</button>
          {hosts.map(h => (
            <span key={h.name} className="flex items-center gap-1">
              <button onClick={() => setHost(h.name)} className={`px-3 py-1.5 rounded-full text-sm ${host === h.name ? 'bg-primary-600 text-white' : 'bg-gray-100 dark:bg-gray-700 text-gray-700 dark:text-gray-300'}`}>{h.name}</button>
              <button onClick={() => delHost(h.name)} title="删除主机" className="text-red-500"><Trash2 className="h-4 w-4" /></button>
            </span>
          ))}
          <button onClick={() => loadContainers(host)} className="px-2 py-1.5 text-gray-500"><RefreshCw className="h-4 w-4" /></button>
        </div>

        {host === 'local'
          ? <p className="text-sm text-gray-500 dark:text-gray-400">本机容器在「容器」页管理；点上方主机名查看远程容器。</p>
          : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead><tr className="text-left text-gray-500 dark:text-gray-400 border-b dark:border-gray-700"><th className="py-2">名称</th><th>镜像</th><th>状态</th><th>操作</th></tr></thead>
                <tbody>
                  {containers.map(c => (
                    <tr key={c.id} className="border-b dark:border-gray-700/50 text-gray-800 dark:text-gray-200">
                      <td className="py-2 font-medium">{c.name}</td><td className="text-gray-500">{c.image}</td>
                      <td><span className={c.state === 'running' ? 'text-emerald-600' : 'text-red-500'}>{c.status}</span></td>
                      <td className="space-x-2 whitespace-nowrap">
                        <button onClick={() => act(c.id, 'start')} title="启动" className="text-emerald-600"><Play className="h-4 w-4 inline" /></button>
                        <button onClick={() => act(c.id, 'stop')} title="停止" className="text-red-500"><Square className="h-4 w-4 inline" /></button>
                        <button onClick={() => act(c.id, 'restart')} title="重启" className="text-blue-500"><RotateCcw className="h-4 w-4 inline" /></button>
                        <button onClick={() => showLogs(c.id)} title="日志" className="text-gray-500"><ScrollText className="h-4 w-4 inline" /></button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
              {containers.length === 0 && <p className="text-sm text-gray-500 py-4">无容器或连接失败</p>}
            </div>
          )}
        {logs && <pre className="mt-4 p-3 rounded-lg bg-gray-900 text-gray-100 text-xs overflow-auto max-h-64 whitespace-pre-wrap">{logs}</pre>}

        <div className="grid sm:grid-cols-3 gap-3 mt-6">
          <input placeholder="主机名，如 oracle" value={newName} onChange={e => setNewName(e.target.value)} className={input} />
          <input placeholder="tcp://10.99.29.134:2375" value={newAddr} onChange={e => setNewAddr(e.target.value)} className={input} />
          <button onClick={addHost} className={`${btn} flex items-center justify-center gap-1`}><Plus className="h-4 w-4" />添加主机</button>
        </div>
      </div>
    </div>
  )
}
