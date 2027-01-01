<script lang="ts">
    import { asset } from '$app/paths';
    import Icon from '#lib/components/Icon.svelte';
    import To from '#lib/components/To.svelte';
    import Top from '#lib/components/Top.svelte';
    import { file } from '#lib/links.ts';
</script>

<Top
    name="Security"
    title="Know each person, and each station"
    description="Roles decide what people may do. Certificates prove which station connects. The audit log keeps the changes."
/>

<section class="band dark" id="roles">
    <div class="inner split">
        <div>
            <p class="label">[ Roles and permissions ]</p>
            <h2>The right access for each person</h2>
            <p class="text">
                Use the roles for admins, operators and viewers, or make your
                own.
            </p>
            <ul>
                <li>
                    A role counts for every site, or for the ones you choose
                </li>
                <li>Nobody can give a role more than they may do themselves</li>
                <li>A change of a role counts at once</li>
            </ul>
        </div>
        <img
            class="picture"
            src={asset('screens/roles-dark.png')}
            alt="The roles of EVcore, with one for the night shift at a single site. Sample data."
            width="2240"
            height="1480"
        />
    </div>
</section>

<section class="band" id="certificates">
    <div class="inner">
        <h2>Certificates for your stations</h2>
        <p class="lede">
            EVcore supports the OCPP security profiles, from a password to a
            client certificate.
        </p>
        <div class="columns">
            <div>
                <Icon name="key" />
                <h3>Profile 1</h3>
                <p class="text">A password for each station.</p>
            </div>
            <div>
                <Icon name="shield" />
                <h3>Profile 2</h3>
                <p class="text">
                    TLS and a password. The station checks the certificate of
                    the gateway.
                </p>
            </div>
            <div>
                <Icon name="certificate" />
                <h3>Profile 3</h3>
                <p class="text">
                    TLS and a client certificate, so both sides prove who they
                    are.
                </p>
            </div>
        </div>
        <p class="lede">
            EVcore has a certificate authority, and asks each station for a new
            certificate 30 days before the old one ends. You can use your own
            authority instead. You cannot revoke a single certificate yet.
        </p>
        <To
            class="more"
            href={file('README.md#give-the-stations-certificates')}
        >
            Give your stations certificates
        </To>
    </div>
</section>

<section class="band dark blocks">
    <div class="inner">
        <h2>Safe by default</h2>
        <div class="columns">
            <div id="audit">
                <Icon name="list" />
                <h3>Audit log</h3>
                <p class="text">
                    It has every change that somebody makes on the web site or
                    through the API, also one that fails.
                </p>
            </div>
            <div>
                <Icon name="users" />
                <h3>Your sign-in</h3>
                <p class="text">
                    Users sign in with Zitadel, or with an OpenID Connect
                    provider that you already have, such as Keycloak.
                </p>
            </div>
            <div>
                <Icon name="database" />
                <h3>Closed to the network</h3>
                <p class="text">
                    Only the gateways answer other hosts. The web site opens to
                    your network when you decide.
                </p>
            </div>
        </div>
    </div>
</section>
