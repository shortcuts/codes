<div class="intro">
<h1>dotfiles</h1>
<p class="role">macOS setup for two Macs, installed by one script.</p>
<p>I use it on one MacBook on Apple silicon, and one Intel Mac mini that runs coding agents. Everything lives in <code>~/.config</code>.</p>
<p><a class="button" href="https://github.com/shortcuts/dotfiles" target="_blank"><svg class="icon" aria-hidden="true"><use href="#i-github" /></svg>View on GitHub</a></p>
<p class="keys">Move between the panes with <kbd>h</kbd> <kbd>j</kbd> <kbd>k</kbd> <kbd>l</kbd>.</p>
</div>

<div class="panes">
<section tabindex="0" aria-labelledby="install" class="wide">

## install {#install}

```sh
git clone https://github.com/shortcuts/dotfiles.git ~/.config
cd ~/.config
make install mac
```

**Read [install.sh](https://github.com/shortcuts/dotfiles/blob/main/install.sh) first.** It is made for my Macs. It deletes `~/.claude`, overwrites `~/.gitconfig`, and changes the login shell and `/etc/hosts`.

**`make install lite` is for the Mac mini only.** It uninstalls desktop apps with their data and turns sleep off.

</section>
<section tabindex="0" aria-labelledby="nvim">

## nvim {#nvim}

[Neovim](https://github.com/shortcuts/dotfiles/tree/main/nvim) in Lua, with lazy.nvim. Each file in `lua/plugins` holds one job. [no-neck-pain](https://no-neck-pain.shrtcts.fr) keeps the code in the middle.

</section>
<section tabindex="0" aria-labelledby="fish">

## fish {#fish}

The [shell](https://github.com/shortcuts/dotfiles/tree/main/fish), with short git functions.

- `gco` picks a branch
- `gl` shows the log
- `gpl` pulls, `gps` pushes
- `gsq` squashes the branch

</section>
<section tabindex="0" aria-labelledby="aerospace">

## aerospace {#aerospace}

[Tiling windows](https://github.com/shortcuts/dotfiles/blob/main/aerospace/aerospace.toml). `alt` and `hjkl` move the focus. borders draws a frame on the active window, like on this page.

</section>
<section tabindex="0" aria-labelledby="rex">

## rex {#rex}

[Terminal and multiplexer](https://github.com/shortcuts/dotfiles/tree/main/rex). One key opens lazygit, Neovim or [radin](https://radin.shrtcts.fr) over the current pane.

</section>
<section tabindex="0" aria-labelledby="claude">

## claude {#claude}

[Claude Code](https://github.com/shortcuts/dotfiles/tree/main/.claude): settings, a status line, a writing style and skills. `~/.claude` links here, so each change is a commit.

</section>
<section tabindex="0" aria-labelledby="mise">

## mise {#mise}

[Languages and tools](https://github.com/shortcuts/dotfiles/tree/main/mise), in two lists: one for both Macs, one for the MacBook only.

</section>
</div>
