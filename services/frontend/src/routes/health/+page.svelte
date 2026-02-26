<script>
	let { data } = $props();
	let healthData = $state(null);
	let loading = $state(true);
	let error = $state(null);
	
	async function fetchHealth() {
		loading = true;
		error = null;
		try {
			const response = await fetch('http://localhost:8080/health');
			healthData = await response.json();
		} catch (e) {
			error = e.message;
		} finally {
			loading = false;
		}
	}
	
	fetchHealth();
</script>

<div class="health-container">
	<h1>System Health</h1>
	
	{#if loading}
		<p>Loading...</p>
	{:else if error}
		<p class="error">Error: {error}</p>
	{:else if healthData}
		<div class="health-card">
			<h2>Status: {healthData.status}</h2>
			<p>Service: {healthData.service}</p>
			<p>Version: {healthData.version}</p>
			<p>Timestamp: {healthData.timestamp}</p>
			
			<h3>Checks</h3>
			{#if healthData.checks}
				<ul>
					{#each Object.entries(healthData.checks) as [key, value]}
						<li>{key}: {value}</li>
					{/each}
				</ul>
			{/if}
			
			{#if healthData.errors && healthData.errors.length > 0}
				<h3 class="errors">Errors</h3>
				<ul class="errors">
					{#each healthData.errors as err}
						<li>{err}</li>
					{/each}
				</ul>
			{/if}
			
			{#if healthData.warnings && healthData.warnings.length > 0}
				<h3 class="warnings">Warnings</h3>
				<ul class="warnings">
					{#each healthData.warnings as warn}
						<li>{warn}</li>
					{/each}
				</ul>
			{/if}
		</div>
	{/if}
	
	<button onclick={fetchHealth}>Refresh</button>
</div>

<style>
	.health-container {
		max-width: 600px;
		margin: 0 auto;
		padding: 40px 20px;
	}
	
	h1 { color: var(--color-primary); }
	
	.health-card {
		background: var(--color-background);
		padding: 30px;
		border-radius: 8px;
		margin: 20px 0;
	}
	
	ul { list-style: none; padding: 0; }
	li { padding: 5px 0; }
	
	.errors { color: var(--color-error); }
	.warnings { color: var(--color-warning); }
	
	button {
		padding: 10px 20px;
		background: var(--color-primary);
		color: white;
		border: none;
		border-radius: var(--border-radius);
		cursor: pointer;
	}
	
	.error { color: var(--color-error); }
</style>
