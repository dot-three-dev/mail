<script>
	let { data } = $props();
</script>

<div class="register-container">
	<div class="register-box">
		<h1>D3-Mail</h1>
		<h2>Register</h2>
		
		<form method="POST" action="/api/auth/register">
			<div class="form-group">
				<label for="email">Email</label>
				<input type="email" id="email" name="email" required />
			</div>
			
			<div class="form-group">
				<label for="first_name">First Name</label>
				<input type="text" id="first_name" name="first_name" />
			</div>
			
			<div class="form-group">
				<label for="last_name">Last Name</label>
				<input type="text" id="last_name" name="last_name" />
			</div>
			
			<div class="form-group">
				<label for="password">Password</label>
				<input type="password" id="password" name="password" required minlength="8" />
			</div>
			
			<button type="submit">Register</button>
		</form>
		
		<p class="switch-link">
			Already have an account? <a href="/login">Login</a>
		</p>
	</div>
</div>

<style>
	.register-container {
		display: flex;
		justify-content: center;
		align-items: center;
		min-height: 100vh;
		background: var(--color-surface);
	}
	
	.register-box {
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
	}
	
	.form-group {
		margin-bottom: 15px;
	}
	
	label {
		display: block;
		margin-bottom: 5px;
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
	}
	
	.switch-link {
		text-align: center;
		margin-top: 20px;
	}
</style>
