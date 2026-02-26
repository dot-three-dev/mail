<script>
	let { data } = $props();
</script>

<div class="page-container">
	<nav class="top-nav">
		<a href="/dashboard">Dashboard</a>
		<a href="/domains">Domains</a>
		<a href="/templates">Templates</a>
		<a href="/campaigns">Campaigns</a>
		<a href="/settings">Settings</a>
	</nav>
	
	<h1>Settings</h1>
	
	<section class="settings-section">
		<h2>Profile Settings</h2>
		<form>
			<div class="form-group">
				<label>Email</label>
				<input type="email" value="user@example.com" disabled />
			</div>
			<div class="form-group">
				<label>First Name</label>
				<input type="text" />
			</div>
			<div class="form-group">
				<label>Last Name</label>
				<input type="text" />
			</div>
			<button type="submit">Save</button>
		</form>
	</section>
	
	<section class="settings-section">
		<h2>Security</h2>
		<form>
			<div class="form-group">
				<label>Current Password</label>
				<input type="password" />
			</div>
			<div class="form-group">
				<label>New Password</label>
				<input type="password" />
			</div>
			<button type="submit">Change Password</button>
		</form>
	</section>
	
	<section class="settings-section">
		<h2>API Keys</h2>
		<button>Generate New API Key</button>
		<p class="hint">Manage API keys for programmatic access</p>
	</section>
</div>

<style>
	.page-container {
		max-width: 800px;
		margin: 0 auto;
		padding: 20px;
	}
	
	.top-nav {
		display: flex;
		gap: 20px;
		padding: 20px 0;
		border-bottom: 1px solid var(--color-border);
		margin-bottom: 30px;
	}
	
	.settings-section {
		background: var(--color-background);
		padding: 30px;
		border-radius: 8px;
		margin-bottom: 20px;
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
		padding: 10px 20px;
		background: var(--color-primary);
		color: white;
		border: none;
		border-radius: var(--border-radius);
		cursor: pointer;
	}
	
	.hint {
		color: var(--color-text-muted);
		font-size: 14px;
		margin-top: 10px;
	}
</style>
