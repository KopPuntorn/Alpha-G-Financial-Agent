// ===== State =====
const API_BASE = '';
let isLoading = false;

// ===== Init =====
document.addEventListener('DOMContentLoaded', () => {
    checkHealth();
    setupTabs();
    setupChatInput();
    setupSearch();
    setupUpload();
});

// ===== Health Check =====
async function checkHealth() {
    const dot = document.getElementById('status-dot');
    const text = document.getElementById('status-text');
    try {
        const res = await fetch(`${API_BASE}/health`);
        if (res.ok) {
            dot.className = 'status-dot online';
            text.textContent = 'Online';
        } else {
            dot.className = 'status-dot offline';
            text.textContent = 'Offline';
        }
    } catch {
        dot.className = 'status-dot offline';
        text.textContent = 'Offline';
    }
}

// ===== Tab Navigation =====
function setupTabs() {
    document.querySelectorAll('.nav-btn').forEach(btn => {
        btn.addEventListener('click', () => {
            const tab = btn.dataset.tab;
            document.querySelectorAll('.nav-btn').forEach(b => b.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(t => t.classList.remove('active'));
            btn.classList.add('active');
            document.getElementById(`tab-${tab}`).classList.add('active');
        });
    });
}

// ===== Chat =====
function setupChatInput() {
    const input = document.getElementById('chat-input');
    input.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' && !e.shiftKey) {
            e.preventDefault();
            sendMessage();
        }
    });
}

function sendQuickMessage(msg) {
    document.getElementById('chat-input').value = msg;
    sendMessage();
}

async function sendMessage() {
    const input = document.getElementById('chat-input');
    const message = input.value.trim();
    if (!message || isLoading) return;

    // Remove welcome
    const welcome = document.querySelector('.welcome-message');
    if (welcome) welcome.remove();

    // Add user message
    addMessage('user', message);
    input.value = '';
    isLoading = true;
    updateSendBtn();

    // Show typing
    const typingEl = addTypingIndicator();

    try {
        const res = await fetch(`${API_BASE}/api/chat`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ message })
        });

        const data = await res.json();

        typingEl.remove();

        if (res.ok) {
            addMessage('ai', data.response, data.metadata, data.tools_used, data.sources);
        } else {
            addMessage('ai', `⚠️ Error: ${data.error || 'Unknown error'}`);
        }
    } catch (err) {
        typingEl.remove();
        addMessage('ai', `⚠️ Connection error: ${err.message}`);
    }

    isLoading = false;
    updateSendBtn();
}

function addMessage(role, content, metadata, toolsUsed, sources) {
    const container = document.getElementById('chat-messages');
    const div = document.createElement('div');
    div.className = `message ${role}`;

    const avatar = role === 'user' ? '👤' : 'α';
    let metaHTML = '';

    if (metadata || toolsUsed || sources) {
        metaHTML = '<div class="message-meta">';
        if (metadata?.model) metaHTML += `<span class="meta-tag">🤖 ${metadata.model}</span>`;
        if (metadata?.fallback) metaHTML += `<span class="meta-tag">⚡ fallback</span>`;
        if (toolsUsed?.length) toolsUsed.forEach(t => metaHTML += `<span class="meta-tag">🔧 ${t}</span>`);
        if (sources?.length) sources.forEach(s => metaHTML += `<span class="meta-tag">📄 ${s}</span>`);
        metaHTML += '</div>';
    }

    div.innerHTML = `
        <div class="message-avatar">${avatar}</div>
        <div class="message-content">${escapeHtml(content)}${metaHTML}</div>
    `;

    container.appendChild(div);
    container.scrollTop = container.scrollHeight;
}

function addTypingIndicator() {
    const container = document.getElementById('chat-messages');
    const div = document.createElement('div');
    div.className = 'message ai';
    div.innerHTML = `
        <div class="message-avatar">α</div>
        <div class="message-content">
            <div class="typing-indicator">
                <span></span><span></span><span></span>
            </div>
        </div>
    `;
    container.appendChild(div);
    container.scrollTop = container.scrollHeight;
    return div;
}

function updateSendBtn() {
    document.getElementById('send-btn').disabled = isLoading;
}

// ===== Search =====
function setupSearch() {
    const threshold = document.getElementById('search-threshold');
    const thresholdValue = document.getElementById('threshold-value');
    threshold.addEventListener('input', () => {
        thresholdValue.textContent = threshold.value;
    });

    document.getElementById('search-input').addEventListener('keydown', (e) => {
        if (e.key === 'Enter') searchDocuments();
    });
}

async function searchDocuments() {
    const query = document.getElementById('search-input').value.trim();
    if (!query) return;

    const threshold = parseFloat(document.getElementById('search-threshold').value);
    const count = parseInt(document.getElementById('search-count').value);
    const resultsContainer = document.getElementById('search-results');

    resultsContainer.innerHTML = '<div class="search-empty">Searching...</div>';

    try {
        const res = await fetch(`${API_BASE}/api/search`, {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ query, threshold, count })
        });

        const data = await res.json();

        if (res.ok && Array.isArray(data) && data.length > 0) {
            resultsContainer.innerHTML = data.map(r => `
                <div class="result-card">
                    <div class="result-header">
                        <span class="result-source">${r.metadata?.source || 'Unknown source'}</span>
                        <span class="result-score">${(r.similarity * 100).toFixed(1)}% match</span>
                    </div>
                    <div class="result-content">${escapeHtml(r.content)}</div>
                </div>
            `).join('');
        } else if (res.ok) {
            resultsContainer.innerHTML = '<div class="search-empty">No results found. Try a different query or lower the threshold.</div>';
        } else {
            resultsContainer.innerHTML = `<div class="search-empty">⚠️ ${data.error || 'Search failed'}</div>`;
        }
    } catch (err) {
        resultsContainer.innerHTML = `<div class="search-empty">⚠️ Connection error: ${err.message}</div>`;
    }
}

// ===== Upload =====
function setupUpload() {
    const zone = document.getElementById('upload-zone');
    const fileInput = document.getElementById('file-input');

    zone.addEventListener('click', () => fileInput.click());

    zone.addEventListener('dragover', (e) => {
        e.preventDefault();
        zone.classList.add('dragover');
    });

    zone.addEventListener('dragleave', () => {
        zone.classList.remove('dragover');
    });

    zone.addEventListener('drop', (e) => {
        e.preventDefault();
        zone.classList.remove('dragover');
        const files = e.dataTransfer.files;
        if (files.length > 0) uploadFile(files[0]);
    });

    fileInput.addEventListener('change', () => {
        if (fileInput.files.length > 0) {
            uploadFile(fileInput.files[0]);
            fileInput.value = '';
        }
    });
}

async function uploadFile(file) {
    if (!file.name.endsWith('.pdf')) {
        alert('Only PDF files are supported');
        return;
    }

    const statusContainer = document.getElementById('upload-status');
    const itemId = Date.now();

    statusContainer.insertAdjacentHTML('afterbegin', `
        <div class="upload-item" id="upload-${itemId}">
            <span>📄</span>
            <span class="filename">${escapeHtml(file.name)}</span>
            <span class="upload-progress">Uploading...</span>
        </div>
    `);

    const formData = new FormData();
    formData.append('file', file);

    try {
        const res = await fetch(`${API_BASE}/api/upload`, {
            method: 'POST',
            body: formData,
        });

        const data = await res.json();
        const item = document.getElementById(`upload-${itemId}`);

        if (res.ok) {
            item.classList.add('success');
            item.querySelector('.upload-progress').textContent = '✓ Processed';
        } else {
            item.classList.add('error');
            item.querySelector('.upload-progress').textContent = `✗ ${data.error || 'Failed'}`;
        }
    } catch (err) {
        const item = document.getElementById(`upload-${itemId}`);
        item.classList.add('error');
        item.querySelector('.upload-progress').textContent = `✗ ${err.message}`;
    }
}

// ===== Utilities =====
function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}
