<script>
	let { data } = $props();
</script>

<div class="page-container">
	<nav class="top-nav">
		<a href="/dashboard">Dashboard</a>
		<a href="/domains">Domains</a>
		<a href="/templates">Templates</a>
		<a href="/campaigns">Campaigns</a>
		<a href="/subscribers">Subscribers</a>
		<a href="/lists" class="active">Lists</a>
	</nav>
	
	<div class="page-header">
		<h1>Subscriber Lists</h1>
		<button>Create List</button>
	</div>
	
	<p class="empty">No lists yet</p>
</div>

<style>
	.page-container { padding: 20px; }
	.top-nav { display: flex; gap: 20px; padding: 20px 0; border-bottom: 1px solid var(--color-border); margin-bottom: 30px; }
	.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }
	button { padding: 10px 20px; background: var(--color-primary); color: white; border: none; border-radius: var(--border-radius); cursor: pointer; }
	.empty { text-align: center; color: var(--color-text-muted); }
</style>
