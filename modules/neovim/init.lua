vim.g.mapleader = " "
vim.g.maplocalleader = " "

-- OSC 52 clipboard so yanks follow the SSH session to the client terminal (set before the provider loads)
vim.g.clipboard = "osc52"

require("nvim-treesitter").setup({
	highlight = { enable = true },
})

-- kj acts as Escape in insert and visual mode
vim.keymap.set("i", "kj", "<Esc>")
vim.keymap.set("v", "kj", "<Esc>")

-- s: save file (simple, no error if no alternate buffer)
vim.keymap.set("n", "s", "<Cmd>write<CR>", { desc = "Save file" })

vim.keymap.set("n", "gg", "gg0")

vim.keymap.set("n", "j", "jzz")
vim.keymap.set("n", "k", "kzz")

vim.keymap.set("v", "J", "j")

vim.keymap.set("v", "K", "k")

-- Window navigation: <C-S-h/j/k/l> without <C-w> prefix
vim.keymap.set("n", "<C-S-h>", "<C-w>h", { desc = "Window left" })
vim.keymap.set("n", "<C-S-j>", "<C-w>j", { desc = "Window down" })
vim.keymap.set("n", "<C-S-k>", "<C-w>k", { desc = "Window up" })
vim.keymap.set("n", "<C-S-l>", "<C-w>l", { desc = "Window right" })

vim.keymap.set("n", "<C-d>", "<C-d>zz", { noremap = true, silent = true })
vim.keymap.set("n", "<C-e>", "<C-u>zz", { noremap = true, silent = true })

vim.keymap.set("n", "<A-k>", ":m .-2<CR>==", { desc = "Move up" })
vim.keymap.set("n", "<A-j>", ":m .+1<CR>==", { desc = "Move down" })

vim.keymap.set("i", "<A-j>", "<Esc>:m .+1<CR>==gi", { desc = "Move down" })
vim.keymap.set("i", "<A-k>", "<Esc>:m .-2<CR>==gi", { desc = "Move up" })

vim.keymap.set("n", "<C-a>", ":<C-u>normal! ggVG<CR>", { silent = true })

vim.keymap.set("x", "<leader>p", '"_dP')

vim.keymap.set("v", "<leader>y", '"+y')
vim.keymap.set("n", "<leader>y", '"+y')

dofile(vim.fn.stdpath("config") .. "/lsp.lua")

require("codediff").setup({})

vim.keymap.set("n", "<leader>gf", ":CodeDiff HEAD<CR>", { desc = "CodeDiff: Toggle diff against HEAD" })

require("blink-cmp").setup({
	keymap = {
		preset = "default",
		["<C-Space>"] = { "show", "show_documentation" },
		["<C-e>"] = { "hide" },
		["<Tab>"] = { "accept", "fallback" },
		["<CR>"] = { "fallback" },
	},
	sources = {
		default = { "lsp", "path", "snippets", "buffer" },
	},
	fuzzy = { implementation = "prefer_rust_with_warning" },
})

require("snacks").setup({
	bigfile = { enabled = true },
	explorer = { enabled = true },
	indent = { enabled = true },
	input = { enabled = true },
	notifier = { enabled = true, style = "compact" },
	picker = {
		enabled = true,
		sources = {
			explorer = {
				hidden = true,
				ignored = true,
			},
			files = {
				hidden = true,
				ignored = true,
			},
		},
	},
	quickfile = { enabled = true },
	scroll = { enabled = false },
	statuscolumn = { enabled = true },
	words = { enabled = true },
})

vim.keymap.set("n", "<leader>ff", function()
	require("snacks").picker.files()
end, { desc = "Find Files" })
vim.keymap.set("n", "<leader>fg", function()
	require("snacks").picker.grep()
end, { desc = "Grep" })
vim.keymap.set("n", "<leader>fb", function()
	require("snacks").picker.buffers()
end, { desc = "Buffers" })
vim.keymap.set("n", "<leader>fh", function()
	require("snacks").picker.help()
end, { desc = "Help Pages" })
vim.keymap.set("n", "<leader>fk", function()
	require("snacks").picker.keymaps()
end, { desc = "Keymaps" })
vim.keymap.set("n", "<leader>fr", function()
	require("snacks").picker.recent()
end, { desc = "Recent Files" })
vim.keymap.set("n", "<leader>fs", function()
	require("snacks").picker.lsp_symbols()
end, { desc = "LSP Symbols" })
vim.keymap.set("n", "<leader>fS", function()
	require("snacks").picker.lsp_workspace_symbols()
end, { desc = "LSP Workspace Symbols" })
vim.keymap.set("n", "<leader>fw", function()
	require("snacks").picker.grep_word()
end, { desc = "Grep Word" })

local harpoon = require("harpoon")
harpoon:setup({})

vim.keymap.set("n", "<leader>ha", function()
	harpoon:list():add()
end, { desc = "Harpoon: Add file" })
vim.keymap.set("n", "<leader>he", function()
	harpoon.ui:toggle_quick_menu(harpoon:list())
end, { desc = "Harpoon: Quick menu" })
vim.keymap.set("n", "<leader>h1", function()
	harpoon:list():select(1)
end, { desc = "Harpoon: File 1" })
vim.keymap.set("n", "<leader>h2", function()
	harpoon:list():select(2)
end, { desc = "Harpoon: File 2" })
vim.keymap.set("n", "<leader>h3", function()
	harpoon:list():select(3)
end, { desc = "Harpoon: File 3" })
vim.keymap.set("n", "<leader>h4", function()
	harpoon:list():select(4)
end, { desc = "Harpoon: File 4" })

-- bufferline.nvim: Chrome-like tabs at the top
require("bufferline").setup({
	options = {
		-- Buffer numbering: none, ordinal, buffer_id, both
		numbers = "none",
		tab_size = 18,
		separator_style = "slant",
		offsets = {
			{
				filetype = "NvimTree",
				text = "Explorer",
				padding = 1,
			},
		},
		buffer_close_icon = "󰅖",
		close_command = "bdelete! %d",
		right_mouse_command = "bdelete! %d",
		left_mouse_command = "buffer %d",
		middle_mouse_command = nil,
		close_icon = "",
		show_buffer_icons = true,
		show_close_icon = false,
		show_tab_indicators = true,
		indicator = {
			icon = "▎",
			style = "icon",
		},
	},
})

-- Keymaps
vim.keymap.set("n", "<leader>bh", function()
	require("bufferline").cycle(-1)
end, { desc = "Previous buffer" })
vim.keymap.set("n", "<leader>bl", function()
	require("bufferline").cycle(1)
end, { desc = "Next buffer" })
vim.keymap.set("n", "<leader>bj", function()
	require("bufferline").move(-1)
end, { desc = "Move buffer tab left" })
vim.keymap.set("n", "<leader>bk", function()
	require("bufferline").move(1)
end, { desc = "Move buffer tab right" })
vim.keymap.set("n", "<leader>bd", function()
	vim.api.nvim_buf_delete(0, {})
end, { desc = "Close buffer" })
vim.keymap.set("n", "<leader>bo", function()
	require("bufferline").close_others()
end, { desc = "Close other buffers" })

vim.keymap.set("n", "<leader>e", function()
	require("snacks").explorer()
end, { desc = "Snacks: Toggle explorer" })

vim.keymap.set("n", "<leader>E", function()
	require("snacks").explorer({
		layout = {
			position = "right",
			width = 40,
		},
	})
end, { desc = "Snacks: Explorer right panel" })

vim.keymap.set("n", "<leader>gg", function()
	require("snacks").terminal("lazygit", { cwd = vim.fn.getcwd() })
end, { desc = "Lazygit" })

require("flash").setup({
	modes = {
		search = { enabled = false },
		char = { enabled = true },
		treesitter = { enabled = true },
	},
	jump = {
		autojump = false,
		history = false,
		register = false,
	},
})

vim.keymap.set({ "n", "x", "o" }, "<leader>j", function()
	require("flash").jump()
end, { desc = "Flash: Jump" })
vim.keymap.set({ "n", "x", "o" }, "<leader>J", function()
	require("flash").treesitter()
end, { desc = "Flash: Treesitter" })

require("conform").setup({
	formatters_by_ft = {
		go = { "lsp" },
		rust = { "lsp" },
		nix = { "nixpkgs-fmt" },
		lua = { "stylua" },
		python = { "ruff" },
		javascript = { "biome" },
		typescript = { "biome" },
		javascriptreact = { "biome" },
		typescriptreact = { "biome" },
		json = { "biome" },
		markdown = { "prettierd" },
		yaml = { "lsp" },
		bash = { "shfmt" },
		dockerfile = { "hadolint" },
		["_"] = { "lsp" },
	},
	format_on_save = false,
})

-- Explicit format on save via BufWritePre (avoids conflict with autosave)
vim.api.nvim_create_autocmd("BufWritePre", {
	group = vim.api.nvim_create_augroup("formatautosave", { clear = true }),
	pattern = "*",
	callback = function(args)
		if vim.bo[args.buf].buftype ~= "" then
			return
		end
		require("conform").format({
			buf = args.buf,
			lsp_fallback = true,
			timeout_ms = 1000,
			async = false,
		})
	end,
})

-- nvim-lint: async linter diagnostics
require("lint").linters_by_ft = {
	python = { "ruff" },
	javascript = { "biomejs" },
	typescript = { "biomejs" },
	javascriptreact = { "biomejs" },
	typescriptreact = { "biomejs" },
}

vim.api.nvim_create_autocmd({ "BufWritePost", "InsertLeave" }, {
	group = vim.api.nvim_create_augroup("nvim-lint", { clear = true }),
	callback = function()
		require("lint").try_lint()
	end,
})

vim.keymap.set({ "n", "v" }, "<leader>F", function()
	require("conform").format({
		lsp_fallback = true,
		async = false,
		timeout_ms = 1000,
	})
end, { desc = "Format" })

-- Ctrl+S: leave insert mode, save, then format
vim.keymap.set("i", "<C-s>", function()
	vim.cmd("stopinsert")
	vim.cmd("silent write")
	require("conform").format({
		lsp_fallback = true,
		async = false,
		timeout_ms = 1000,
	})
end, { desc = "Leave insert, save & format" })

vim.keymap.set("n", "<C-s>", function()
	vim.cmd("silent write")
	require("conform").format({
		lsp_fallback = true,
		async = false,
		timeout_ms = 1000,
	})
end, { desc = "Save & format" })

vim.opt.number = true
vim.opt.relativenumber = true
vim.opt.termguicolors = true

vim.cmd.colorscheme("moonfly")
vim.opt.tabstop = 4
vim.opt.shiftwidth = 4
vim.opt.expandtab = true
vim.opt.mouse = "a"
vim.opt.clipboard = "unnamedplus"
vim.opt.undofile = true
vim.opt.ignorecase = true
vim.opt.smartcase = true
vim.opt.updatetime = 250

-- Autosave: save automatically on certain events
vim.api.nvim_create_autocmd({ "InsertLeave", "TextChanged", "TextChangedI" }, {
	pattern = "*",
	callback = function()
		if vim.bo.modified and vim.bo.buftype == "" then
			vim.cmd.write()
		end
	end,
})

-- persistence.nvim: auto-save/restore session (like LazyVim)
require("persistence").setup({
	options = { "buffers", "curdir", "tabpages", "winsize", "help", "globals" },
	need = 0,
})

-- Auto-restore session on startup (only if nvim opened without file args)
vim.api.nvim_create_autocmd("VimEnter", {
	group = vim.api.nvim_create_augroup("persistence_autoload", { clear = true }),
	nested = true,
	callback = function()
		if vim.fn.argc(-1) == 0 then
			require("persistence").load()
		end
	end,
})
