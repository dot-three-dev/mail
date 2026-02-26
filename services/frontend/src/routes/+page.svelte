<script>
	let { data } = $props();
</script>

<div class="container">
	<header>
		<h1>D3-Mail</h1>
		<nav>
			<a href="/login">Login</a>
			<a href="/register">Register</a>
			<a href="/dashboard">Dashboard</a>
		</nav>
	</header>
	
	<main>
		<h2>Welcome to D3-Mail</h2>
		<p>A modular, self-hosted unified email platform</p>
		
		<div class="features">
			<div class="feature">
				<h3>Transactional Email</h3>
				<p>Send reliable transactional emails with templates</p>
			</div>
			<div class="feature">
				<h3>Marketing Campaigns</h3>
				<p>Manage subscribers and run campaigns</p>
			</div>
			<div class="feature">
				<h3>Domain Management</h3>
				<p>DKIM, SPF, DMARC verification</p>
			</div>
		</div>
	</main>
</div>

<style>
	:global(:root) {
		--color-primary: #3b82f6;
		--color-secondary: #6366f1;
		--color-success: #22c55e;
		--color-warning: #f59e0b;
		--color-error: #ef4444;
		--color-background: #ffffff;
		--color-surface: #f9fafb;
		--color-text: #111827;
		--color-text-muted: #6b7280;
		--color-border: #e5e7eb;
		--font-family: system-ui, -apple-system, sans-serif;
	}
	
	.container {
		font-family: var(--font-family);
		max-width: 1200px;
		margin: 0 auto;
		padding: 20px;
	}
	
	header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		padding: 20px 0;
		border-bottom: 1px solid var(--color-border);
	}
	
	nav a {
		margin-left: 20px;
		color: var(--color-primary);
		text-decoration: none;
	}
	
	nav a:hover {
		text-decoration: underline;
	}
	
	.features {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
		gap: 20px;
		margin-top: 40px;
	}
	
	.feature {
		padding: 20px;
		background: var(--color-surface);
		border-radius: 8px;
		border: 1px solid var(--color-border);
	}
	
	.feature h3 {
		color: var(--color-primary);
		margin-top: 0;
	}
</style>
