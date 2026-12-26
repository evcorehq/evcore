<script lang="ts" module>
    /** The profile that needs a certificate of the station. */
    const withCertificate = 3;
    /** The first profile with TLS. A station asks for a certificate there. */
    const withTls = 2;

    /** Returns the subject in the fields, or null when they are not in use. */
    export function subjectIn(
        profile: number,
        serialNumber: string,
        organization: string,
    ) {
        return profile >= withTls && serialNumber !== ''
            ? { serialNumber, organization }
            : null;
    }

    const profiles = [
        'No password and no TLS',
        'Password',
        'Password and TLS',
        'Certificate of the station',
    ];
</script>

<script lang="ts">
    interface Props {
        profile: number;
        serialNumber: string;
        organization: string;
    }

    let {
        profile = $bindable(),
        serialNumber = $bindable(),
        organization = $bindable(),
    }: Props = $props();
    const id = $props.id();
    const required = $derived(profile === withCertificate);
</script>

<fieldset>
    <legend>Security profile</legend>
    {#each profiles as name, number (number)}
        <label class="check">
            <input
                type="radio"
                name="{id}-profile"
                value={number}
                bind:group={profile}
            />
            {number}: {name}
        </label>
    {/each}
</fieldset>
{#if profile >= withTls}
    <div class="field">
        <label for="{id}-serial-number">
            Serial number, the common name (CN) of the certificate
        </label>
        <input
            id="{id}-serial-number"
            bind:value={serialNumber}
            required={required || organization !== ''}
            maxlength="64"
        />
    </div>
    <div class="field">
        <label for="{id}-organization">
            Organization (O) of the certificate
        </label>
        <input
            id="{id}-organization"
            bind:value={organization}
            required={required || serialNumber !== ''}
            maxlength="64"
        />
    </div>
    {#if !required}
        <p class="hint">
            Leave both empty for a station that needs no certificate.
        </p>
    {/if}
{/if}
