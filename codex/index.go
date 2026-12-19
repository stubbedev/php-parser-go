package codex

func (m Member) NumParams() int { return int(m.r().params.count) }

func (m Member) Param(i int) Param { return Param{m.f, m.r().params.first + uint32(i)} }

func (m Member) NumAssertions() int { return int(m.signature().asserts.count) }
