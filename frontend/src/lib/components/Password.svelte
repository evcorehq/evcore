<script lang="ts">
    interface Props {
        /** The password as OCPP 1.6 writes it. */
        authorizationKey: string;
        /** The same password as OCPP 2.0.1 and 2.1 write it. */
        basicAuthPassword: string;
    }

    const { authorizationKey, basicAuthPassword }: Props = $props();
</script>

<p>
    Set this password in the station now, in the form of its OCPP version.
    EVCore does not show it again.
</p>
<dl>
    <div>
        <dt>OCPP 1.6, AuthorizationKey</dt>
        <dd><code>{authorizationKey}</code></dd>
    </div>
    <div>
        <dt>OCPP 2.0.1 and 2.1, BasicAuthPassword</dt>
        <dd><code>{basicAuthPassword}</code></dd>
    </div>
</dl>

<style>
    code {
        overflow-wrap: anywhere;
    }
</style>
