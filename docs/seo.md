# Getting found on Google, npm and GitHub

No one can guarantee the #1 spot. Search engines also weigh downloads, GitHub stars, and links from other sites. Everything we control is already set up:

| Where | What is done |
| --- | --- |
| npm search | Rich description and 40+ keywords in [`npm/metadata.json`](../npm/metadata.json), including the common spelling "command shortener" |
| npm package page | The README starts with the search phrase "command shortener and alias manager", has badges and an FAQ |
| Google | A website (`website/`) with title, description, canonical URL, Open Graph and Twitter cards, JSON-LD structured data (SoftwareApplication and FAQ), `robots.txt` and `sitemap.xml` |
| Social sharing | A 1200×630 preview image (`website/og-image.png`) |

## Steps only the repository owner can do

These change public settings, so do them yourself once:

1. **Turn on the website:** *Settings* → *Pages* → *Source*: **GitHub Actions**. The site is published when `website/` changes on the `production` branch.
2. **Set the repository description, website and topics.** Topics are one of the biggest factors for GitHub search:

   ```bash
   gh repo edit Sajid-tech/command-shortner-cli \
     --description "Command shortener & alias manager CLI: save long terminal commands as short aliases, run project tasks, workflows and dev stacks. bash, zsh, fish, PowerShell." \
     --homepage "https://sajid-tech.github.io/command-shortner-cli/" \
     --add-topic cli --add-topic command-line --add-topic alias --add-topic alias-manager \
     --add-topic command-shortener --add-topic shortcuts --add-topic productivity \
     --add-topic developer-tools --add-topic terminal --add-topic shell --add-topic bash \
     --add-topic zsh --add-topic fish --add-topic powershell --add-topic task-runner \
     --add-topic golang --add-topic devtools --add-topic mcp --add-topic automation
   ```

3. **Set the social preview image:** *Settings* → *General* → *Social preview* → upload `website/og-image.png`.
4. **Tell Google about the site:** add it in [Google Search Console](https://search.google.com/search-console) and submit `https://sajid-tech.github.io/command-shortner-cli/sitemap.xml`.

## What helps most after that

- **Links from other sites**: a short post on dev.to, Hashnode, Reddit (r/commandline, r/golang), or Hacker News "Show HN"
- **Adding boost to "awesome" lists** on GitHub, such as awesome-cli-apps and awesome-shell
- **Stars and downloads** grow ranking on both npm and GitHub over time
- **Regular releases**: npm ranks actively maintained packages higher

## About the package name

The npm name is `command-shortner` (missing an "e"). Many people search for "command shortener". The keywords and README cover both spellings. If you ever want a correctly spelled name too, you could publish a small `command-shortener` package that depends on `command-shortner`.
