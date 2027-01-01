<script lang="ts">
    import PasswordForm from '#lib/components/PasswordForm.svelte';
    import { session } from '#lib/session.svelte.ts';

    let changed = $state(false);
</script>

<svelte:head><title>Change password – EVCore</title></svelte:head>

<div class="heading"><h1>Change password</h1></div>

<div role="status">
    {#if changed}<p>Your password is changed.</p>{/if}
</div>

{#if !session.managesUsers}
    <p>Another provider signs you in, so change your password there.</p>
{:else if !changed && session.user}
    <PasswordForm user={session.user.name} done={() => (changed = true)} />
{/if}
