package main

func tray(m *manager, open, quit func()) { open(); select {} }
