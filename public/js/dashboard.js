document.addEventListener('DOMContentLoaded', () => {
    const token = localStorage.getItem('token');
    if (!token) { window.location.href = '/'; return; }

    const authHeaders = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
    };

    // State
    let tasks = [], groups = [], subjects = [];

    // --- TABS LOGIC ---
    document.querySelectorAll('.tab-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            document.querySelectorAll('.tab-btn').forEach(b => b.classList.remove('active'));
            document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
            e.target.classList.add('active');
            document.getElementById(e.target.dataset.tab).classList.add('active');
        });
    });

    // --- MODAL LOGIC ---
    document.querySelectorAll('.close-btn').forEach(btn => {
        btn.addEventListener('click', (e) => {
            document.getElementById(e.target.dataset.modal).classList.remove('active');
        });
    });

    function openModal(modalId) {
        document.getElementById(modalId).classList.add('active');
    }
    
    function closeModal(modalId) {
        document.getElementById(modalId).classList.remove('active');
    }

    // --- FETCH DATA ---
    async function apiRequest(endpoint, method = 'GET', body = null) {
        const options = { method, headers: authHeaders };
        if (body) options.body = JSON.stringify(body);
        const res = await fetch(`/api/v1${endpoint}`, options);
        if (res.status === 401) { localStorage.removeItem('token'); window.location.href = '/'; return null; }
        if (!res.ok) { const err = await res.json(); throw new Error(err.error || 'Terjadi kesalahan API'); }
        if (res.status === 204) return true;
        return res.json();
    }

    async function loadAll() {
        try {
            [groups, subjects, tasks] = await Promise.all([
                apiRequest('/groups'),
                apiRequest('/subjects'),
                apiRequest('/tasks')
            ]);
            renderGroups();
            renderSubjects();
            renderTasks();
            populateSelects();
        } catch (e) {
            console.error(e);
        }
    }

    function populateSelects() {
        const sSelect = document.getElementById('subject_id');
        const gSelect = document.getElementById('group_id');
        sSelect.innerHTML = '<option value="">Pilih Mata Kuliah...</option>';
        gSelect.innerHTML = '<option value="">Pilih Grup Kelas...</option>';
        subjects.forEach(s => sSelect.insertAdjacentHTML('beforeend', `<option value="${s.ID}">${s.name}</option>`));
        groups.forEach(g => gSelect.insertAdjacentHTML('beforeend', `<option value="${g.ID}">${g.name}</option>`));
    }

    // --- TASKS CRUD ---
    const taskForm = document.getElementById('taskForm');
    document.getElementById('btnAddTask').addEventListener('click', () => {
        taskForm.reset();
        document.getElementById('task_id').value = '';
        document.getElementById('taskModalTitle').innerText = 'Tambah Tugas Baru';
        openModal('taskModal');
    });

    taskForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const id = document.getElementById('task_id').value;
        const payload = {
            title: document.getElementById('title').value,
            description: document.getElementById('description').value,
            subject_id: parseInt(document.getElementById('subject_id').value),
            group_id: parseInt(document.getElementById('group_id').value),
            deadline: new Date(document.getElementById('deadline').value).toISOString(),
            recurrence: document.getElementById('recurrence').value
        };

        try {
            if (id) await apiRequest(`/tasks/${id}`, 'PUT', payload);
            else await apiRequest('/tasks', 'POST', payload);
            closeModal('taskModal');
            loadAll();
        } catch (err) { alert(err.message); }
    });

    function renderTasks() {
        const tbody = document.getElementById('taskTableBody');
        tbody.innerHTML = '';
        if (!tasks || tasks.length === 0) { tbody.innerHTML = '<tr><td colspan="5" style="text-align:center">Tidak ada tugas.</td></tr>'; return; }

        tasks.forEach(task => {
            const date = new Date(task.deadline);
            const formattedDate = date.toLocaleDateString('id-ID', { day:'numeric', month:'short', year:'numeric', hour:'2-digit', minute:'2-digit' });
            let recBadge = '';
            if (task.recurrence === 'daily') recBadge = ' <span style="font-size:0.8rem; background:var(--primary-color); padding:2px 6px; border-radius:4px; color:#fff">Harian</span>';
            if (task.recurrence === 'weekly') recBadge = ' <span style="font-size:0.8rem; background:var(--primary-color); padding:2px 6px; border-radius:4px; color:#fff">Mingguan</span>';
            if (task.recurrence === 'monthly') recBadge = ' <span style="font-size:0.8rem; background:var(--primary-color); padding:2px 6px; border-radius:4px; color:#fff">Bulanan</span>';

            const tr = document.createElement('tr');
            tr.innerHTML = `
                <td>${task.title}${recBadge}</td>
                <td>${task.Subject ? task.Subject.name : ''}</td>
                <td>${task.Group ? task.Group.name : ''}</td>
                <td>${formattedDate}</td>
                <td>
                    <button class="action-btn" onclick="editTask(${task.ID})">Edit</button>
                    <button class="action-btn complete" onclick="completeTask(${task.ID})">Selesai</button>
                </td>
            `;
            tbody.appendChild(tr);
        });
    }

    window.editTask = (id) => {
        const task = tasks.find(t => t.ID === id);
        if(!task) return;
        document.getElementById('taskModalTitle').innerText = 'Edit Tugas';
        document.getElementById('task_id').value = task.ID;
        document.getElementById('title').value = task.title;
        document.getElementById('description').value = task.description;
        document.getElementById('subject_id').value = task.subject_id;
        document.getElementById('group_id').value = task.group_id;
        document.getElementById('deadline').value = task.deadline.slice(0, 16); // format datetime-local
        document.getElementById('recurrence').value = task.recurrence || 'none';
        openModal('taskModal');
    };

    window.completeTask = async (id) => {
        if(!confirm('Tandai tugas ini sebagai selesai?')) return;
        try {
            await apiRequest(`/tasks/${id}/complete`, 'POST');
            loadAll();
        } catch(e) { alert(e.message); }
    };

    // --- GROUPS CRUD ---
    const groupForm = document.getElementById('groupForm');
    document.getElementById('btnAddGroup').addEventListener('click', () => {
        groupForm.reset();
        document.getElementById('group_id_val').value = '';
        document.getElementById('groupModalTitle').innerText = 'Tambah Grup Baru';
        openModal('groupModal');
    });

    groupForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const id = document.getElementById('group_id_val').value;
        const payload = {
            name: document.getElementById('group_name').value,
            chat_id: document.getElementById('group_chat_id').value
        };
        try {
            if (id) await apiRequest(`/groups/${id}`, 'PUT', payload);
            else await apiRequest('/groups', 'POST', payload);
            closeModal('groupModal');
            loadAll();
        } catch (err) { alert(err.message); }
    });

    function renderGroups() {
        const tbody = document.getElementById('groupTableBody');
        tbody.innerHTML = '';
        if (!groups || groups.length === 0) { tbody.innerHTML = '<tr><td colspan="4" style="text-align:center">Tidak ada grup.</td></tr>'; return; }
        groups.forEach(g => {
            tbody.innerHTML += `<tr>
                <td>${g.ID}</td><td>${g.name}</td><td>${g.chat_id}</td>
                <td>
                    <button class="action-btn" onclick="editGroup(${g.ID})">Edit</button>
                    <button class="action-btn delete" onclick="deleteGroup(${g.ID})">Hapus</button>
                </td>
            </tr>`;
        });
    }

    window.editGroup = (id) => {
        const g = groups.find(x => x.ID === id);
        if(!g) return;
        document.getElementById('groupModalTitle').innerText = 'Edit Grup';
        document.getElementById('group_id_val').value = g.ID;
        document.getElementById('group_name').value = g.name;
        document.getElementById('group_chat_id').value = g.chat_id;
        openModal('groupModal');
    };

    window.deleteGroup = async (id) => {
        if(!confirm('Yakin ingin menghapus grup ini? Tugas yang terkait mungkin akan error.')) return;
        try { await apiRequest(`/groups/${id}`, 'DELETE'); loadAll(); } catch(e) { alert(e.message); }
    };

    // --- SUBJECTS CRUD ---
    const subjectForm = document.getElementById('subjectForm');
    document.getElementById('btnAddSubject').addEventListener('click', () => {
        subjectForm.reset();
        document.getElementById('subject_id_val').value = '';
        document.getElementById('subjectModalTitle').innerText = 'Tambah Mata Kuliah';
        openModal('subjectModal');
    });

    subjectForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        const id = document.getElementById('subject_id_val').value;
        const payload = {
            name: document.getElementById('subject_name').value,
            code: document.getElementById('subject_code').value
        };
        try {
            if (id) await apiRequest(`/subjects/${id}`, 'PUT', payload);
            else await apiRequest('/subjects', 'POST', payload);
            closeModal('subjectModal');
            loadAll();
        } catch (err) { alert(err.message); }
    });

    function renderSubjects() {
        const tbody = document.getElementById('subjectTableBody');
        tbody.innerHTML = '';
        if (!subjects || subjects.length === 0) { tbody.innerHTML = '<tr><td colspan="4" style="text-align:center">Tidak ada mata kuliah.</td></tr>'; return; }
        subjects.forEach(s => {
            tbody.innerHTML += `<tr>
                <td>${s.ID}</td><td>${s.name}</td><td>${s.code}</td>
                <td>
                    <button class="action-btn" onclick="editSubject(${s.ID})">Edit</button>
                    <button class="action-btn delete" onclick="deleteSubject(${s.ID})">Hapus</button>
                </td>
            </tr>`;
        });
    }

    window.editSubject = (id) => {
        const s = subjects.find(x => x.ID === id);
        if(!s) return;
        document.getElementById('subjectModalTitle').innerText = 'Edit Mata Kuliah';
        document.getElementById('subject_id_val').value = s.ID;
        document.getElementById('subject_name').value = s.name;
        document.getElementById('subject_code').value = s.code;
        openModal('subjectModal');
    };

    window.deleteSubject = async (id) => {
        if(!confirm('Yakin ingin menghapus mata kuliah ini?')) return;
        try { await apiRequest(`/subjects/${id}`, 'DELETE'); loadAll(); } catch(e) { alert(e.message); }
    };

    // INIT
    loadAll();

    document.getElementById('logoutBtn').addEventListener('click', () => {
        localStorage.removeItem('token');
        window.location.href = '/';
    });
});
