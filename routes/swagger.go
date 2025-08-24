package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func getSwaggerUI() string {
	return `<!DOCTYPE html>
<html lang="pt-BR">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Agenda API - Swagger CRUD</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif; background: #fafafa; }
        .container { max-width: 1200px; margin: 0 auto; padding: 20px; }
        .header { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); color: white; padding: 30px; border-radius: 12px; margin-bottom: 30px; text-align: center; }
        .endpoint-card { background: white; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); margin-bottom: 20px; overflow: hidden; }
        .endpoint-header { padding: 20px; cursor: pointer; display: flex; align-items: center; border-left: 4px solid; }
        .endpoint-header:hover { background: #f8f9fa; }
        .method { padding: 6px 12px; border-radius: 4px; color: white; font-weight: bold; margin-right: 15px; min-width: 70px; text-align: center; }
        .get { background: #61affe; border-color: #61affe; } .post { background: #49cc90; border-color: #49cc90; }
        .put { background: #fca130; border-color: #fca130; } .delete { background: #f93e3e; border-color: #f93e3e; }
        .endpoint-body { padding: 20px; border-top: 1px solid #eee; display: none; }
        .form-group { margin-bottom: 15px; }
        .form-group label { display: block; margin-bottom: 5px; font-weight: 600; color: #333; }
        .form-control { width: 100%; padding: 10px; border: 1px solid #ddd; border-radius: 4px; font-size: 14px; }
        .btn { padding: 10px 20px; border: none; border-radius: 4px; cursor: pointer; font-weight: 600; transition: all 0.3s; }
        .btn-primary { background: #007bff; color: white; } .btn-primary:hover { background: #0056b3; }
        .btn-success { background: #28a745; color: white; } .btn-success:hover { background: #1e7e34; }
        .response { margin-top: 15px; padding: 15px; background: #f8f9fa; border-radius: 4px; border-left: 4px solid #28a745; }
        .error { border-left-color: #dc3545; background: #f8d7da; }
        .auth-section { background: #fff3cd; padding: 15px; border-radius: 4px; margin-bottom: 20px; border-left: 4px solid #ffc107; }
        .token-input { display: flex; gap: 10px; margin-top: 10px; }
        .toggle { font-size: 18px; margin-left: auto; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>🚀 Agenda API - Swagger CRUD Interativo</h1>
            <p>Interface completa para testar todos os endpoints da API</p>
            <p><strong>Base URL:</strong> http://localhost:3001</p>
        </div>

        <div class="auth-section">
            <h3>🔐 Autenticação JWT</h3>
            <p>Para testar rotas protegidas, primeiro faça login e configure o token:</p>
            <div class="token-input">
                <input type="text" id="authToken" placeholder="Cole aqui seu token JWT..." class="form-control">
                <button onclick="setAuthToken()" class="btn btn-primary">Definir Token</button>
            </div>
        </div>

        <!-- Health Check -->
        <div class="endpoint-card">
            <div class="endpoint-header get" onclick="toggleEndpoint('health')">
                <span class="method get">GET</span>
                <span>/health - Health Check</span>
                <span class="toggle">▼</span>
            </div>
            <div id="health" class="endpoint-body">
                <button onclick="testHealth()" class="btn btn-success">Testar</button>
                <div id="health-response" class="response" style="display:none;"></div>
            </div>
        </div>

        <!-- Register -->
        <div class="endpoint-card">
            <div class="endpoint-header post" onclick="toggleEndpoint('register')">
                <span class="method post">POST</span>
                <span>/api/register - Registrar Usuário</span>
                <span class="toggle">▼</span>
            </div>
            <div id="register" class="endpoint-body">
                <div class="form-group">
                    <label>Nome:</label>
                    <input type="text" id="reg-name" class="form-control" placeholder="João Silva">
                </div>
                <div class="form-group">
                    <label>Email:</label>
                    <input type="email" id="reg-email" class="form-control" placeholder="joao@email.com">
                </div>
                <div class="form-group">
                    <label>Senha:</label>
                    <input type="password" id="reg-password" class="form-control" placeholder="123456">
                </div>
                <div class="form-group">
                    <label>Telefone:</label>
                    <input type="text" id="reg-phone" class="form-control" placeholder="(11) 99999-9999">
                </div>
                <button onclick="registerUser()" class="btn btn-success">Registrar</button>
                <div id="register-response" class="response" style="display:none;"></div>
            </div>
        </div>

        <!-- Login -->
        <div class="endpoint-card">
            <div class="endpoint-header post" onclick="toggleEndpoint('login')">
                <span class="method post">POST</span>
                <span>/api/login - Fazer Login</span>
                <span class="toggle">▼</span>
            </div>
            <div id="login" class="endpoint-body">
                <div class="form-group">
                    <label>Email:</label>
                    <input type="email" id="login-email" class="form-control" placeholder="joao@email.com">
                </div>
                <div class="form-group">
                    <label>Senha:</label>
                    <input type="password" id="login-password" class="form-control" placeholder="123456">
                </div>
                <button onclick="loginUser()" class="btn btn-success">Login</button>
                <div id="login-response" class="response" style="display:none;"></div>
            </div>
        </div>

        <!-- Get Users -->
        <div class="endpoint-card">
            <div class="endpoint-header get" onclick="toggleEndpoint('users')">
                <span class="method get">GET</span>
                <span>/api/users - Listar Usuários 🔒</span>
                <span class="toggle">▼</span>
            </div>
            <div id="users" class="endpoint-body">
                <button onclick="getUsers()" class="btn btn-success">Listar Usuários</button>
                <div id="users-response" class="response" style="display:none;"></div>
            </div>
        </div>

        <!-- Get Profile -->
        <div class="endpoint-card">
            <div class="endpoint-header get" onclick="toggleEndpoint('profile')">
                <span class="method get">GET</span>
                <span>/api/profile - Meu Perfil 🔒</span>
                <span class="toggle">▼</span>
            </div>
            <div id="profile" class="endpoint-body">
                <button onclick="getProfile()" class="btn btn-success">Ver Perfil</button>
                <div id="profile-response" class="response" style="display:none;"></div>
            </div>
        </div>
    </div>

    <script>
        let authToken = '';

        function setAuthToken() {
            authToken = document.getElementById('authToken').value;
            if (authToken) {
                alert('Token configurado! Agora você pode testar as rotas protegidas.');
            }
        }

        function toggleEndpoint(id) {
            const element = document.getElementById(id);
            element.style.display = element.style.display === 'none' ? 'block' : 'none';
        }

        function showResponse(elementId, data, isError = false) {
            const element = document.getElementById(elementId);
            element.style.display = 'block';
            element.className = isError ? 'response error' : 'response';
            element.innerHTML = '<pre>' + JSON.stringify(data, null, 2) + '</pre>';
        }

        async function testHealth() {
            try {
                const response = await fetch('/health');
                const data = await response.json();
                showResponse('health-response', data);
            } catch (error) {
                showResponse('health-response', {error: error.message}, true);
            }
        }

        async function registerUser() {
            try {
                const userData = {
                    name: document.getElementById('reg-name').value,
                    email: document.getElementById('reg-email').value,
                    password: document.getElementById('reg-password').value,
                    phone: document.getElementById('reg-phone').value
                };

                const response = await fetch('/api/register', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(userData)
                });

                const data = await response.json();
                showResponse('register-response', data, !response.ok);
            } catch (error) {
                showResponse('register-response', {error: error.message}, true);
            }
        }

        async function loginUser() {
            try {
                const loginData = {
                    email: document.getElementById('login-email').value,
                    password: document.getElementById('login-password').value
                };

                const response = await fetch('/api/login', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify(loginData)
                });

                const data = await response.json();
                
                if (response.ok && data.token) {
                    document.getElementById('authToken').value = data.token;
                    authToken = data.token;
                    alert('Login realizado! Token copiado automaticamente.');
                }
                
                showResponse('login-response', data, !response.ok);
            } catch (error) {
                showResponse('login-response', {error: error.message}, true);
            }
        }

        async function getUsers() {
            try {
                const response = await fetch('/api/users', {
                    headers: { 'Authorization': 'Bearer ' + authToken }
                });

                const data = await response.json();
                showResponse('users-response', data, !response.ok);
            } catch (error) {
                showResponse('users-response', {error: error.message}, true);
            }
        }

        async function getProfile() {
            try {
                const response = await fetch('/api/profile', {
                    headers: { 'Authorization': 'Bearer ' + authToken }
                });

                const data = await response.json();
                showResponse('profile-response', data, !response.ok);
            } catch (error) {
                showResponse('profile-response', {error: error.message}, true);
            }
        }
    </script>
</body>
</html>`
}

func SetupSwaggerRoutes(r *gin.Engine) {
	r.GET("/swagger", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, getSwaggerUI())
	})
}
