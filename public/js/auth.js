document.addEventListener('DOMContentLoaded', () => {
    const loginForm = document.getElementById('loginForm');
    if (!loginForm) return;

    // Redirect to dashboard if already logged in
    if (localStorage.getItem('token')) {
        window.location.href = '/dashboard.html';
    }

    loginForm.addEventListener('submit', async (e) => {
        e.preventDefault();
        
        const username = document.getElementById('username').value;
        const password = document.getElementById('password').value;
        const errorMsg = document.getElementById('error-msg');
        const submitBtn = loginForm.querySelector('button');

        submitBtn.textContent = 'Memuat...';
        submitBtn.disabled = true;

        try {
            const res = await fetch('/api/v1/login', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ username, password })
            });

            const data = await res.json();

            if (!res.ok) {
                throw new Error(data.error || 'Login gagal. Periksa username dan password.');
            }

            // Save token
            localStorage.setItem('token', data.token);
            // Redirect
            window.location.href = '/dashboard.html';

        } catch (err) {
            errorMsg.textContent = err.message;
            errorMsg.style.display = 'block';
        } finally {
            submitBtn.textContent = 'Masuk Sistem';
            submitBtn.disabled = false;
        }
    });
});
