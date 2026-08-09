<template>
  <div class="request-form">
    <!-- cURL 导入 -->
    <div class="form-group">
      <label>cURL 命令导入</label>
      <div class="curl-row">
        <textarea
          v-model="curlInput"
          placeholder="粘贴 cURL 命令，如: curl -X POST https://api.example.com -H 'Content-Type: application/json' -d '{...}'"
          rows="2"
          class="curl-textarea"
        ></textarea>
        <button class="btn-curl-parse" @click="parseCurl">解析</button>
      </div>
    </div>

    <div class="form-row">
      <div class="form-group method-group">
        <label>方法</label>
        <select v-model="model.method">
          <option v-for="m in methods" :key="m" :value="m">{{ m }}</option>
        </select>
      </div>
      <div class="form-group url-group">
        <label>URL</label>
        <input
          type="text"
          v-model="model.url"
          placeholder="https://example.com/api"
        />
      </div>
    </div>

    <div class="form-group">
      <label>请求头</label>
      <div class="headers-list">
        <div v-for="(h, idx) in model.headers" :key="idx" class="header-row">
          <input v-model="h.key" placeholder="Header Name" class="header-key" />
          <input v-model="h.value" placeholder="Header Value" class="header-value" />
          <button class="btn-remove" @click="removeHeader(idx)">x</button>
        </div>
      </div>
      <button class="btn-add" @click="addHeader">+ 添加请求头</button>
    </div>

    <div class="form-group">
      <label>请求体</label>
      <textarea
        v-model="model.body"
        placeholder='{"key": "value"}'
        rows="4"
      ></textarea>
    </div>

    <div class="form-row">
      <div class="form-group">
        <label>连接超时 (秒)</label>
        <input type="number" v-model.number="model.connectTimeout" min="1" />
      </div>
      <div class="form-group">
        <label>总超时 (秒)</label>
        <input type="number" v-model.number="model.timeout" min="1" />
      </div>
      <div class="form-group checkbox-group">
        <label>
          <input type="checkbox" v-model="model.insecureSkipTLS" />
          忽略 TLS 验证
        </label>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
const model = defineModel({ type: Object, required: true })

const methods = ['GET', 'POST', 'PUT', 'DELETE', 'PATCH', 'HEAD']
const curlInput = ref('')

function addHeader() {
  model.value.headers.push({ key: '', value: '' })
}

function removeHeader(idx) {
  model.value.headers.splice(idx, 1)
}

function parseCurl() {
  const raw = curlInput.value.trim()
  if (!raw) return

  try {
    const result = parseCurlCommand(raw)
    if (result.url) model.value.url = result.url
    if (result.method) model.value.method = result.method
    if (result.headers && result.headers.length) {
      model.value.headers = result.headers
    }
    if (result.body) model.value.body = result.body
    if (result.insecureSkipTLS) model.value.insecureSkipTLS = true
    curlInput.value = ''
  } catch (e) {
    alert('cURL 解析失败: ' + e.message)
  }
}

function parseCurlCommand(input) {
  // 移除多行拼接的反斜杠和换行
  let cmd = input.replace(/\\\s*\n/g, ' ').trim()
  // 移除开头的 curl
  cmd = cmd.replace(/^curl\s+/i, '')

  const result = { url: '', method: 'GET', headers: [], body: '' }

  // 提取 -X / --request
  const methodMatch = cmd.match(/(?:-X|--request)\s+([A-Z]+)/i)
  if (methodMatch) {
    result.method = methodMatch[1].toUpperCase()
    cmd = cmd.replace(methodMatch[0], '')
  }

  // 提取 -H / --header
  const headerRegex = /(?:-H|--header)\s+(?:'([^']*)'|"([^"]*)")/g
  let hMatch
  while ((hMatch = headerRegex.exec(cmd)) !== null) {
    const headerStr = hMatch[1] || hMatch[2]
    const colonIdx = headerStr.indexOf(':')
    if (colonIdx > 0) {
      result.headers.push({
        key: headerStr.substring(0, colonIdx).trim(),
        value: headerStr.substring(colonIdx + 1).trim(),
      })
    }
  }
  cmd = cmd.replace(/(?:-H|--header)\s+(?:'[^']*'|"[^"]*")/g, '')

  // 提取 -d / --data / --data-raw / --data-binary
  const bodyRegex = /(?:-d|--data(?:-raw|-binary)?)\s+(?:'([^']*)'|"([^"]*)")/g
  let bMatch
  const bodyParts = []
  while ((bMatch = bodyRegex.exec(cmd)) !== null) {
    bodyParts.push(bMatch[1] || bMatch[2] || '')
  }
  if (bodyParts.length) {
    result.body = bodyParts.join('')
    if (!methodMatch) result.method = 'POST' // 有 body 默认 POST
  }
  cmd = cmd.replace(/(?:-d|--data(?:-raw|-binary)?)\s+(?:'[^']*'|"[^"]*")/g, '')

  // 提取 --insecure / -k
  if (/(?:--insecure|-k)\b/.test(cmd)) {
    // 这个信息会通过 model 传递，这里记录在结果中
    result.insecureSkipTLS = true
    cmd = cmd.replace(/(?:--insecure|-k)\b/g, '')
  }

  // 提取 URL（剩余部分中的 http/https 链接）
  const urlMatch = cmd.match(/['"]?(https?:\/\/[^\s'"]+)['"]?/)
  if (urlMatch) {
    result.url = urlMatch[1]
  }

  return result
}
</script>

<style scoped>
.request-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.form-row {
  display: flex;
  gap: 12px;
}

.form-group {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.method-group { width: 100px; }
.url-group { flex: 1; }

label {
  font-size: 12px;
  color: #8b949e;
}

input[type="text"],
input[type="number"],
select,
textarea {
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  padding: 8px 10px;
  color: #e1e4e8;
  font-size: 13px;
  outline: none;
  transition: border-color 0.2s;
}

input:focus, select:focus, textarea:focus {
  border-color: #58a6ff;
}

textarea {
  resize: vertical;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
}

.headers-list {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.header-row {
  display: flex;
  gap: 6px;
}

.header-key, .header-value {
  flex: 1;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 4px;
  padding: 6px 8px;
  color: #e1e4e8;
  font-size: 12px;
}

.btn-add, .btn-remove {
  background: none;
  border: 1px solid #30363d;
  border-radius: 4px;
  color: #8b949e;
  font-size: 12px;
  cursor: pointer;
  padding: 4px 8px;
}

.btn-add {
  align-self: flex-start;
  margin-top: 4px;
}

.btn-add:hover { color: #58a6ff; border-color: #58a6ff; }
.btn-remove:hover { color: #f85149; border-color: #f85149; }

.curl-row {
  display: flex;
  gap: 8px;
  align-items: flex-start;
}

.curl-textarea {
  flex: 1;
  background: #0d1117;
  border: 1px solid #30363d;
  border-radius: 6px;
  padding: 8px 10px;
  color: #e1e4e8;
  font-size: 12px;
  font-family: 'Cascadia Code', 'Fira Code', monospace;
  outline: none;
  resize: vertical;
}

.curl-textarea:focus {
  border-color: #58a6ff;
}

.btn-curl-parse {
  padding: 8px 16px;
  background: #21262d;
  border: 1px solid #30363d;
  border-radius: 6px;
  color: #58a6ff;
  font-size: 13px;
  cursor: pointer;
  white-space: nowrap;
  transition: all 0.2s;
}

.btn-curl-parse:hover {
  background: #30363d;
  border-color: #58a6ff;
}

.checkbox-group {
  justify-content: flex-end;
}

.checkbox-group label {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
  color: #e1e4e8;
  cursor: pointer;
}
</style>
