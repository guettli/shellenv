# ssh

From time to time, you need to reach a server: to read a log, to check a config, to see why
something fails. For that, you use `ssh`.

```bash
ssh admin@web01.example.com      # log in to a server
exit                             # back to your machine (or Ctrl-D)
```

**Use a key, not a password.** Create one key pair once, on your machine:

```bash
ssh-keygen -t ed25519            # press Enter for the default file; set a passphrase
ssh-copy-id admin@web01.example.com
```

`ssh-keygen` creates a private key (`~/.ssh/id_ed25519`, never share it) and a public key
(`~/.ssh/id_ed25519.pub`). `ssh-copy-id` puts the public key on the server. From now on, ssh
logs you in with the key.

**Give servers short names** in `~/.ssh/config`:

```text
Host web01
    HostName web01.example.com
    User admin
```

Now `ssh web01` is enough. `scp`, `rsync`, git, VS Code and Ansible use the same names.

**Type the passphrase once, not every time.** Add this at the top of `~/.ssh/config`:

```text
Host *
    AddKeysToAgent yes
```

Then the ssh agent keeps the unlocked key after the first use. Linux desktops and macOS start
an agent for you. In WSL, Git Bash, MSYS2 and on servers there is often none, and ssh keeps
asking. Then add this to `~/.bashrc`: it starts one agent and every terminal uses it.

```bash
# One ssh agent for all terminals
ssh-add -l >/dev/null 2>&1
if [ $? -eq 2 ]; then   # 2: no agent reachable
    export SSH_AUTH_SOCK="$HOME/.ssh/agent.sock"
    ssh-add -l >/dev/null 2>&1
    if [ $? -eq 2 ]; then
        rm -f "$SSH_AUTH_SOCK"
        eval "$(ssh-agent -a "$SSH_AUTH_SOCK")" >/dev/null
    fi
fi
```

**On the server, read before you think:**

```bash
systemctl status nginx            # is the service running? the last log lines
journalctl -u nginx -f            # follow its log (Ctrl-C stops)
sudo tail -f /var/log/nginx/error.log   # follow a log file
df -h                             # free disk space
free -h                           # free memory
```

## Look, don't touch { #look-dont-touch }

!!! postit "Looking at files via ssh is OK. Changing things via ssh is not OK. Stop that!"

    Every time you do change something by hand on a server, take a post-it and write in fat
    letters:

    **TODO, automate: &lt;what you did&gt;**

    A change by hand is gone from memory next week. Nobody reviewed it, nobody can repeat it,
    and the next server does not get it.

    The post-it becomes a [script](ci-cd.md#bash-strict-mode) or an
    [Ansible](https://docs.ansible.com/) playbook, and that becomes a pull request that
    [CI checks](ci-cd.md#ci) and [CD](ci-cd.md#cd) rolls out. Then the post-it goes in the bin.

See the [OpenSSH manual](https://www.openssh.com/manual.html) for more, or ask your favorite AI
tool.
