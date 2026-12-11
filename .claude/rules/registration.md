---
description: The login and redirect pages Quillborne serves from the samna_auth prophet, the files that hold them and how a deploy uploads them
paths: ["deploy/sauth/**"]
---

# Registration

1. Quillborne is the app `quillborne` on the tst prophet, the app the deployed service signs in as; a local run reaches no prophet (`setup.md`). There is no prd app. The app, its organization Knights of the Cauldron, claims, clients and codes are written through `sauth` as a signed in user on the user's word, never seeded and never from a pipeline, and nothing about them is stored here: the live state is `sauth app manifest --app quillborne` and `sauth app page get --app quillborne`.
2. `deploy/sauth/pages/login.html` and `deploy/sauth/pages/redirect.html` are the login and redirect pages of the app, Go html/templates the prophet renders at sign in and after it (the `sauth` skill), and the only files of the app this repo holds. They carry the plain design as static HTML and CSS on tokens declared in the page: a centred card on a flat ground, the name in Cinzel and the body in Inter, flat fields and one filled accent button per active provider, in Vellum by default and in Golden Wood under a dark colour scheme.
3. The `page` job of `.github/workflows/azure-deploy.yml` uploads both files on every tst deploy to `vars.SAUTH_ENDPOINT`, as the client `secrets.SAUTH_CLIENT_ID` and `secrets.SAUTH_CLIENT_SECRET` of the `tst` GitHub environment, a `samna_client` of the `quillborne` app with write on Knights of the Cauldron, its secret never in a file. The job never runs for prd. The command per kind, from the repo root, is `sauth app page replace <kind> --app quillborne --upload deploy/sauth/pages/<kind>.html --yes`.
4. By hand, from the repo root under a `sauth login` session on tst, on the user's word. Login: `sauth --global --config tst app page replace login --app quillborne --upload deploy/sauth/pages/login.html --yes`.
5. Redirect: `sauth --global --config tst app page replace redirect --app quillborne --upload deploy/sauth/pages/redirect.html --yes`.
6. `replace` renders a page against sample data before it stores it, and a 400 names the template error with its line. `sauth --global --config tst api POST /api/app/quillborne/page/<kind>/preview --data "$(jq -n --rawfile t deploy/sauth/pages/<kind>.html '{template:$t,providers:"active"}')"` renders one without storing it; a login preview takes `providers` as `none`, `active` or `inactive`, and `panel`, `error` and `login_hint`, a redirect preview `user`.
7. `sauth --global --config tst app page get --app quillborne --json` reads what is live; its `template` is the file, byte for byte. The login page is served at `<prophet>/login/quillborne`.
