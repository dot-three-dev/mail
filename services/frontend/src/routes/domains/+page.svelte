<script>
	let { data } = $props();
	let domains = $state([]);
</script>

<div class="page-container">
	<nav class="top-nav">
		<a href="/dashboard">Dashboard</a>
		<a href="/domains" class="active">Domains</a>
		<a href="/templates">Templates</a>
		<a href="/campaigns">Campaigns</a>
	</nav>
	
	<div class="page-header">
		<h1>Domains</h1>
		<button>Add Domain</button>
	</div>
	
	<table class="data-table">
		<thead>
			<tr>
				<th>Domain</th>
				<th>Type</th>
				<th>SPF</th>
				<th>DKIM</th>
				<th>DMARC</th>
				<th>Status</th>
				<th>Actions</th>
			</tr>
		</thead>
		<tbody>
			<tr>
				<td colspan="7" class="empty">No domains configured</td>
			</tr>
		</tbody>
	</table>
</div>

<style>
	.page-container {
		padding: 20px;
	}
	
	.top-nav {
		display: flex;
		gap: 20px;
		padding: 20px 0;
		border-bottom: 1px solid var(--color-border);
		margin-bottom: 30px;
	}
	
	.page-header {
		display: flex;
		justify-content: space-between;
		align-items: center;
		margin-bottom: 20px;
	}
	
	button {
		padding: 10px 20px;
		background: var(--color-primary);
		color: white;
		border: none;
		border-radius: var(--border-radius);
		cursor: pointer;
	}
	
	.data-table {
		width: 100%;
		border-collapse: collapse;
		background: var(--color-background);
		border-radius: 8px;
		overflow: hidden;
	}
	
	th, td {
		padding: 15px;
		text-align: left;
		border-bottom: 1px solid var(--color-border);
	}
	
	th {
		background: var(--color-surface);
	}
	
	.empty {
		text-align: center;
		color: var(--color-text-muted);
	}
</style>
