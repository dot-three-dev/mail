<script>
	let { data } = $props();
</script>

<div class="dashboard">
	<aside class="sidebar">
		<h2>D3-Mail</h2>
		<nav>
			<a href="/dashboard" class="active">Dashboard</a>
			<a href="/domains">Domains</a>
			<a href="/templates">Templates</a>
			<a href="/campaigns">Campaigns</a>
			<a href="/subscribers">Subscribers</a>
			<a href="/lists">Lists</a>
			<a href="/settings">Settings</a>
		</nav>
	</aside>
	
	<main class="content">
		<header>
			<h1>Dashboard</h1>
			<div class="user-info">
				<span>Welcome, User</span>
				<a href="/login">Logout</a>
			</div>
		</header>
		
		<div class="stats-grid">
			<div class="stat-card">
				<h3>Total Emails</h3>
				<p class="stat-value">0</p>
			</div>
			<div class="stat-card">
				<h3>Sent Today</h3>
				<p class="stat-value">0</p>
			</div>
			<div class="stat-card">
				<h3>Open Rate</h3>
				<p class="stat-value">0%</p>
			</div>
			<div class="stat-card">
				<h3>Click Rate</h3>
				<p class="stat-value">0%</p>
			</div>
		</div>
		
		<div class="recent-activity">
			<h2>Recent Activity</h2>
			<p>No recent activity</p>
		</div>
	</main>
</div>

<style>
	.dashboard {
		display: flex;
		min-height: 100vh;
	}
	
	.sidebar {
		width: 250px;
		background: var(--color-text);
		color: var(--color-background);
		padding: 20px;
	}
	
	.sidebar h2 {
		color: var(--color-primary);
		margin-bottom: 30px;
	}
	
	.sidebar nav {
		display: flex;
		flex-direction: column;
	}
	
	.sidebar nav a {
		color: var(--color-background);
		padding: 12px;
		border-radius: var(--border-radius);
		margin-bottom: 5px;
	}
	
	.sidebar nav a:hover, .sidebar nav a.active {
		background: var(--color-primary);
	}
	
	.content {
		flex: 1;
		padding: 30px;
		background: var(--color-surface);
	}
	
	header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 30px;
	}
	
	.user-info {
		display: flex;
		gap: 20px;
	}
	
	.stats-grid {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
		gap: 20px;
		margin-bottom: 30px;
	}
	
	.stat-card {
		background: var(--color-background);
		padding: 20px;
		border-radius: 8px;
		box-shadow: 0 2px 5px rgba(0,0,0,0.05);
	}
	
	.stat-card h3 {
		font-size: 14px;
		color: var(--color-text-muted);
		margin-bottom: 10px;
	}
	
	.stat-value {
		font-size: 32px;
		font-weight: bold;
		color: var(--color-primary);
	}
	
	.recent-activity {
		background: var(--color-background);
		padding: 20px;
		border-radius: 8px;
	}
</style>
