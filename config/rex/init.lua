-- Migrated from ~/.config/tmux/tmux.conf

-- Tabs (tmux windows)
rex.bind("alt+shift+left", "client.tab.previous")
rex.bind("alt+shift+right", "client.tab.next")
rex.bind("alt+shift+h", "client.tab.previous")
rex.bind("alt+shift+l", "client.tab.next")

-- Pane focus
rex.bind("alt+left", "pane.focus", { direction = "left" })
rex.bind("alt+up", "pane.focus", { direction = "up" })
rex.bind("alt+down", "pane.focus", { direction = "down" })
rex.bind("alt+right", "pane.focus", { direction = "right" })
rex.bind("alt+h", "pane.focus", { direction = "left" })
rex.bind("alt+j", "pane.focus", { direction = "up" })
rex.bind("alt+k", "pane.focus", { direction = "down" })
rex.bind("alt+l", "pane.focus", { direction = "right" })

-- Pane splits (tmux prefix ctrl+b)
rex.bind("ctrl+b>h", "pane.split", { direction = "right" })
rex.bind("ctrl+b>v", "pane.split", { direction = "down" })

-- Send ctrl+b to programs that use it
rex.bind("ctrl+b>ctrl+b", "pane.send_key", { key = "ctrl+b" })
