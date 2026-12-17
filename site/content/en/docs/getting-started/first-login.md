---
title: First login
description: Connect Jellystics to your Jellyfin server with an API key, then sign in with a Jellyfin administrator account.
---

The first time you open Jellystics, a two-step setup asks how to reach Jellyfin, then who you are. It only happens
once: the server address and the key are stored in the database.

::: steps
### Create a Jellyfin API key

Jellystics reads your libraries, users and sessions with a Jellyfin API key, a token that does not depend on any user
account.

1. Open Jellyfin with an administrator account.
2. Go to **Dashboard → API Keys** and click **+**.
3. Name it `Jellystics` and confirm.
4. Copy the key that appears in the list.

::: tip One key per application
A dedicated key can be revoked without touching anything else. Do not reuse a key from another tool.
:::

### Enter the Jellyfin URL and the key

Open Jellystics (`http://<host>:3000`). The **Connect Jellyfin** screen asks for:

| Field | What to enter |
|---|---|
| **Jellyfin URL** | The address of Jellyfin **as seen from the Jellystics container**, with `http://` or `https://`: `http://192.168.1.10:8096`, or `http://jellyfin:8096` on a shared Docker network. |
| **API key** | The key you just created. |

Click **Connect**.

![Setup screen](shot:setup "The Connect Jellyfin step: the Jellyfin URL as Jellystics reaches it, and the API key.")

::: warning The URL is used by the server, not by your browser
Jellystics, inside its container, calls this address. `http://localhost:8096` only works if Jellyfin runs in the same
container, which is never the case. A public address such as `https://jellyfin.example.com` works too, but a LAN or
Docker address is faster and does not depend on your Internet connection.
:::

### Sign in with a Jellyfin administrator

The **Sign in** screen shows *Connected to* and your server name. Enter the username and password of a **Jellyfin
administrator**: Jellystics checks them with Jellyfin, it has no passwords of its own.

![Sign-in screen](shot:login "Sign in with your Jellyfin account. Only Jellyfin administrators can open the dashboard.")

| Message | Cause | Fix |
|---|---|---|
| Administrator access required | The account is not an administrator in Jellyfin. | Use an admin account. Regular users get [My statistics](/docs/plugin/my-statistics) inside Jellyfin instead. |
| Invalid username or password | Jellyfin refused the credentials. | Try them in Jellyfin first. |
| Jellyfin server unreachable | Jellystics cannot reach the URL. | Check the URL from inside the container (below). |
| Failed to connect to Jellyfin | The URL was saved but Jellystics cannot reach it. | Same check. |

::: warning Saved a wrong URL?
Once a URL is stored, the setup screen does not come back, and you cannot sign in to fix it in the settings. Clear the
stored URL in the database, then reload the page to get the **Connect Jellyfin** screen again:

```bash
docker exec jellystics-db psql -U postgres -d jellystics -c 'UPDATE app_config SET "JF_HOST" = NULL;'
```
:::

### Check the connection

The setup checks that Jellyfin answers, but not that the API key is valid. Open **Settings → Configuration**, type the
API key again in the **Jellyfin server** card and click **Test connection**. You should read *Connected to* followed by
your server name.

![Configuration settings](shot:settings-config "Settings → Configuration: the Jellyfin server card with Test connection, then the plugin and data quality cards.")

If Jellyfin is unreachable, test the URL from inside the Jellystics container (the image includes `wget`):

```bash
docker exec jellystics wget -qO- http://192.168.1.10:8096/System/Info/Public
```

A JSON answer with `ServerName` means the network path works.
:::

The dashboard opens on the overview. It stays mostly empty until the first full sync has run and someone has played
something: continue with the [first steps](/docs/getting-started/first-steps).

## Skip the setup with environment variables

On a new installation you can pre-fill the server with `JF_HOST` and `JF_API_KEY`:

```yaml title="docker-compose.yml (jellystics service)"
    environment:
      # …
      JF_HOST: http://jellyfin:8096
      JF_API_KEY: "your-jellyfin-api-key"
```

They are only used while no server is stored: a server saved in the setup or in the settings always wins. With them,
Jellystics goes straight to **Sign in**.

## How sign-in works

- Jellystics signs you in against Jellyfin and keeps a session tied to your Jellyfin token. Like Jellyfin, you stay
  signed in until you log out.
- Every 5 minutes the session is checked against Jellyfin: if the token is revoked, or the account is no longer an
  administrator, the session ends.
- **Log out** (user menu) also revokes the Jellyfin token.

More in [sign-in and sessions](/docs/administration/sign-in-and-sessions).

## Change the server later

**Settings → Configuration → Jellyfin server** changes the URL or the key at any time. Leave **API key** empty to keep
the stored one.

## Next steps

::: cards
- [First steps](/docs/getting-started/first-steps) Run the first sync and check that plays are recorded.
- [Install the plugin](/docs/getting-started/install-plugin) Exact statistics and My statistics for every user.
:::
