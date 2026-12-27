package tui

func (m *Model) moveDown() {
	lastIndex := len(m.hosts) - 1

	if m.cursor < lastIndex {
		m.cursor++
	}
}

func (m *Model) moveUp() {
	if m.cursor > 0 {
		m.cursor--
	}
}

func (m *Model) moveFirst() {
	m.cursor = 0
}

func (m *Model) moveLast() {
	m.cursor = max(0, len(m.hosts)-1)
}

func (m *Model) ensureCursorVisible(height int) {
	if height <= 0 || len(m.hosts) == 0 {
		m.offset = 0
		return
	}
	switch {
	case m.cursor < m.offset:
		m.offset = m.cursor
	case m.cursor >= m.offset+height:
		m.offset = m.cursor - height + 1
	}
	m.offset = max(0, min(m.offset, len(m.hosts)-height))
}
