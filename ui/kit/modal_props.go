//----------------------------------------
//
// Copyright yanghy. All Rights Reserved.
//
// Licensed under Apache License Version 2.0, January 2004
//
// https://www.apache.org/licenses/LICENSE-2.0
//
//----------------------------------------

package kit

// modal_props.go — Modal 配置面（官方 ModalProps，复用 G1 弹窗宿主语义）。

// ModalProps configures one Modal.
type ModalProps struct {
	Open        bool
	OpenSet     bool
	Title       string
	Content     string
	OkText      string
	CancelText  string
	OkType      string
	Width       float64
	WidthSet    bool
	Centered    bool
	Closable    bool
	ClosableSet bool
	Mask        bool
	MaskSet     bool
	MaskClosable *bool
	Keyboard    bool
	KeyboardSet bool
	Footer      bool // false=无默认页脚
	FooterSet   bool
	ConfirmLoading bool
	ViewportW   float64 // 宿主视口（遮罩铺满）
	ViewportH   float64
	OnOk        func()
	OnCancel    func()
	AfterClose  func()
	TrackID     string
}

// DefaultModalProps returns antd 6.5.1 aligned defaults.
func DefaultModalProps() ModalProps {
	return ModalProps{
		OkText:     "OK",
		CancelText: "Cancel",
		OkType:     "primary",
		Width:      520,
		Closable:   true,
		Mask:       true,
		Keyboard:   true,
		Footer:     true,
		ViewportW:  1200,
		ViewportH:  800,
	}
}

// ModalToHostConfig projects Modal props onto the G1 confirm config.
func ModalToHostConfig(p ModalProps) ModalHostConfirmConfig {
	cfg := ModalHostConfirmConfig{
		Kind:            ModalHostKindConfirm,
		Title:           p.Title,
		Content:         p.Content,
		OkText:          p.OkText,
		CancelText:      p.CancelText,
		Width:           p.Width,
		WidthSet:        p.WidthSet,
		Centered:        p.Centered,
		Mask:            ModalHostMask{Enabled: p.Mask},
		MaskSet:         p.MaskSet,
		Keyboard:        p.Keyboard,
		KeyboardSet:     p.KeyboardSet,
		Closable:        p.Closable,
		ClosableSet:     p.ClosableSet,
		OkLoading:       p.ConfirmLoading,
	}
	if p.MaskClosable != nil {
		cfg.MaskClosable = p.MaskClosable
	}
	return cfg
}
