package node_definition

// RegisterGeminiNodes registra todos os nodes do Google Gemini organizados por Action Group.
func RegisterGeminiNodes(reg *NodeRegistry) {
	// === TEXT ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_MESSAGE",
		DisplayName:    "Message a Model",
		Description:    "Send a text prompt to Gemini and receive a generated response",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties: []NodeProperty{
			{
				DisplayName: "Model",
				Name:        "model",
				Type:        "options",
				Default:     "gemini-1.5-flash",
				Required:    true,
				Options: []OptionValue{
					{Name: "Gemini 1.5 Flash", Value: "gemini-1.5-flash"},
					{Name: "Gemini 1.5 Pro", Value: "gemini-1.5-pro"},
					{Name: "Gemini 2.0 Flash", Value: "gemini-2.0-flash"},
				},
			},
			{
				DisplayName: "Prompt",
				Name:        "prompt",
				Type:        "string",
				Required:    true,
				Placeholder: "Enter your prompt here. Use {{variables}} for dynamic content.",
			},
			{
				DisplayName: "Temperature",
				Name:        "temperature",
				Type:        "number",
				Default:     float64(0.7),
				Description: "0 = deterministic, 1 = creative",
			},
		},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_SUMMARIZE",
		DisplayName:    "Summarize Text",
		Description:    "Generate a concise summary of the input text",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_TEXT_TRANSLATE",
		DisplayName:    "Translate Text",
		Description:    "Translate text between languages using Gemini",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_text_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === IMAGE ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_IMAGE_GENERATE",
		DisplayName:    "Generate Image",
		Description:    "Generate an image from a text description using Gemini",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_image_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_IMAGE_ANALYZE",
		DisplayName:    "Analyze Image",
		Description:    "Describe or extract information from an image",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_image_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === AUDIO ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_AUDIO_TRANSCRIBE",
		DisplayName:    "Transcribe Audio",
		Description:    "Convert audio file to text",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_audio_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_AUDIO_SPEECH",
		DisplayName:    "Generate Speech",
		Description:    "Convert text to speech audio",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_audio_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === VIDEO ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_VIDEO_ANALYZE",
		DisplayName:    "Analyze Video",
		Description:    "Analyze and extract information from a video",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_video_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === DOCUMENT ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_DOC_PROCESS",
		DisplayName:    "Process Document",
		Description:    "Extract structured data from PDF/DOCX files",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_document_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === FILE SEARCH ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_FILE_SEARCH",
		DisplayName:    "Search Files",
		Description:    "Semantic search across uploaded files",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_file_search_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})

	// === MEDIA FILE ACTIONS ===
	reg.RegisterComingSoon(NodeDescriptor{
		Type:           "GEMINI_MEDIA_UPLOAD",
		DisplayName:    "Upload Media",
		Description:    "Upload media files to Gemini for processing",
		Icon:           "/logos/gemini.svg",
		Category:       "action",
		RootCategoryID: "action",
		IntegrationID:  "google_gemini",
		GroupID:        "gemini_media_file_actions",
		Version:        1,
		Inputs:         []PortDef{{Name: "main", Type: "main"}},
		Outputs:        []PortDef{{Name: "main", Type: "main"}},
		Properties:     []NodeProperty{},
	})
}
