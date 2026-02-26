<script>
	let { data } = $props();
</script>

<div class="login-container">
	<div class="login-box">
		<h1>D3-Mail</h1>
		<h2>Login</h2>
		
		<form method="POST" action="/api/auth/login">
			<div class="form-group">
				<label for="email">Email</label>
				<input type="email" id="email" name="email" required />
			</div>
			
			<div class="form-group">
				<label for="password">Password</label>
				<input type="password" id="password" name="password" required />
			</div>
			
			<button type="submit">Login</button>
		</form>
		
		<p class="switch-link">
			Don't have an account? <a href="/register">Register</a>
		</p>
	</div>
</div>

<style>
	.login-container {
		display: flex;
		justify-content: center;
		align-items: center;
		min-height: 100vh;
		background: var(--color-surface);
	}
	
	.login-box {
		background: var(--color-background);
		padding: 40px;
		border-radius: 8px;
		box-shadow: 0 2px 10px rgba(0,0,0,0.1);
		width: 100%;
		max-width: 400px;
	}
	
	h1 {
		color: var(--color-primary);
		text-align: center;
		margin-bottom: 10px;
	}
	
	h2 {
		text-align: center;
		margin-bottom: 30px;
		color: var(--color-text);
	}
	
	.form-group {
		margin-bottom: 20px;
	}
	
	label {
		display: block;
		margin-bottom: 5px;
		color: var(--color-text);
	}
	
	input {
		width: 100%;
		padding: 10px;
		border: 1px solid var(--color-border);
		border-radius: var(--border-radius);
	}
	
	button {
		width: 100%;
		padding: 12px;
		background: var(--color-primary);
		color: white;
		border: none;
		border-radius: var(--border-radius);
		cursor: pointer;
		font-size: 16px;
	}
	
	button:hover {
		background: var(--color-secondary);
	}
	
	.switch-link {
		text-align: center;
		margin-top: 20px;
	}
</style>
