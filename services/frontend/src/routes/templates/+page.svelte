<script>
	let { data } = $props();
</script>

<div class="page-container">
	<nav class="top-nav">
		<a href="/dashboard">Dashboard</a>
		<a href="/domains">Domains</a>
		<a href="/templates" class="active">Templates</a>
		<a href="/campaigns">Campaigns</a>
	</nav>
	
	<div class="page-header">
		<h1>Email Templates</h1>
		<button>Create Template</button>
	</div>
	
	<div class="templates-grid">
		<div class="template-card">
			<h3>Welcome Email</h3>
			<p>Sent when a new user registers</p>
			<span class="status active">Active</span>
		</div>
		<div class="template-card">
			<h3>Password Reset</h3>
			<p>Sent when user requests password reset</p>
			<span class="status active">Active</span>
		</div>
	</div>
</div>

<style>
	.page-container { padding: 20px; }
	.top-nav { display: flex; gap: 20px; padding: 20px 0; border-bottom: 1px solid var(--color-border); margin-bottom: 30px; }
	.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
	button { padding: 10px 20px; background: var(--color-primary); color: white; border: none; border-radius: var(--border-radius); cursor: pointer; }
	.templates-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(250px, 1fr)); gap: 20px; }
	.template-card { background: var(--color-background); padding: 20px; border-radius: 8px; border: 1px solid var(--color-border); }
	.status { display: inline-block; padding: 4px 8px; border-radius: 4px; font-size: 12px; background: var(--color-success); color: white; }
</style>
