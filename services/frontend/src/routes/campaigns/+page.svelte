<script>
	let { data } = $props();
</script>

<div class="page-container">
	<nav class="top-nav">
		<a href="/dashboard">Dashboard</a>
		<a href="/domains">Domains</a>
		<a href="/templates">Templates</a>
		<a href="/campaigns" class="active">Campaigns</a>
		<a href="/subscribers">Subscribers</a>
		<a href="/lists">Lists</a>
	</nav>
	
	<div class="page-header">
		<h1>Campaigns</h1>
		<button>Create Campaign</button>
	</div>
	
	<div class="campaigns-list">
		<p class="empty">No campaigns yet. Create your first campaign!</p>
	</div>
</div>

<style>
	.page-container { padding: 20px; }
	.top-nav { display: flex; gap: 20px; padding: 20px 0; border-bottom: 1px solid var(--color-border); margin-bottom: 30px; }
	.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
	button { padding: 10px 20px; background: var(--color-primary); color: white; border: none; border-radius: var(--border-radius); cursor: pointer; }
	.empty { text-align: center; color: var(--color-text-muted); padding: 40px; }
</style>
