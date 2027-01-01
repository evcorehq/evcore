<script lang="ts">
    import { asset } from '$app/paths';
    import To from './To.svelte';
</script>

<section class="close">
    <div class="inner">
        <p class="label">// Start with the code</p>
        <h2>Own your charging network</h2>
        <div class="actions">
            <To class="button" href="/get-started/">Get started</To>
            <To class="more" href="/roadmap/">See the roadmap</To>
        </div>
    </div>
    <div class="stage glow">
        <img
            src={asset('screens/station-dark.png')}
            alt=""
            width="2240"
            height="1660"
            loading="lazy"
        />
    </div>
</section>

<style>
    .close {
        padding-block-start: clamp(4.5rem, 9vw, 7rem);
        text-align: center;
    }

    h2 {
        font-size: clamp(2.75rem, 7vw, 5.5rem);
    }

    .actions {
        justify-content: center;
    }

    .stage {
        height: clamp(12rem, 30vw, 24rem);
        margin-block-start: 7rem;
    }

    img {
        position: absolute;
        inset: -4rem 0 auto;
        width: min(56rem, 100% - 2 * var(--edge));
        height: auto;
        margin-inline: auto;
        border: 0.5rem solid #3a3840;
        border-radius: 1rem;
    }
</style>
