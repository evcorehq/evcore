<script lang="ts">
    import To from '#lib/components/To.svelte';
</script>

<svelte:head><title>Page not found | EVcore</title></svelte:head>

<section class="band">
    <div class="inner">
        <p class="label mark">404</p>
        <h1>This page does not exist</h1>
        <p class="actions"><To class="button" href="/">Go to the start</To></p>
    </div>
</section>

<style>
    h1 {
        font-size: clamp(2.5rem, 6vw, 4.5rem);
    }
</style>
