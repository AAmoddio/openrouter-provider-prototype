package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Model struct is in the manditory format to qualify as an OpenRouter provider
type Model struct {
	ID                          string       `json:"id"`
	HuggingFaceID               string       `json:"huggin_face_id"`
	Name                        string       `json:"name"`
	Created                     int64        `json:"created"`
	InputModalities             []string     `json:"input_modalities"`
	OutputModalities            []string     `json:"output_modalities"`
	Quantization                string       `json:"quantization"`
	ContextLength               int          `json:"context_length"`
	MaxOutputLength             int          `json:"max_output_length"`
	Pricing                     Pricing      `json:"pricing"`
	SupportedSamplingParameters []string     `json:"supported_sampling_parameters"`
	SupportedFeatures           []string     `json:"supported_features"`
	Description                 string       `json:"description"`
	Datacenters                 []Datacenter `json:"datacenters"`
}

type Pricing struct {
	Prompt         string `json:"prompt"`
	Completion     string `json:"completion"`
	Image          string `json:"image"`
	Request        string `json:"request"`
	InputCacheRead string `json:"input_cache_read"`
}

type Datacenter struct {
	CountryCode string `json:"country_code"`
}

//--------------------------------------------------------------------------//

// Models list based on ResetData staging environment
var models = []Model{
	{
		ID:               "openai/gpt-oss-20b",
		HuggingFaceID:    "openai/gpt-oss-20b",
		Name:             "OpenAI: GPT-OSS 20B",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "fp8",
		ContextLength:    128000, // as per platform staging env
		MaxOutputLength:  9999,   // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.000001", // $1.00/1M tokens
			Completion:     "0.000005", // $5.00/1M tokens
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "OpenAI's open source 20B parameter model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "zai/glm-4.7-fp8",
		HuggingFaceID:    "zai-org/GLM-4.7-FP8",
		Name:             "ZAI: GLM-4.7 FP8",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "fp8",
		ContextLength:    32768, // as per platform staging env
		MaxOutputLength:  9999,  // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.000001",
			Completion:     "0.000005",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "ZAI's GLM 4.7 model in FP8 quantization",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "nvidia/nemotron-nano-2-vl",
		HuggingFaceID:    "nvidia/NVIDIA-Nemotron-Nano-12B-v2-VL-BF16",
		Name:             "NVIDIA: Nemotron Nano",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text", "image"},
		OutputModalities: []string{"text"},
		Quantization:     "BF16", // Question: What quantization are we running for each model?
		ContextLength:    4096,   // as per platform staging env
		MaxOutputLength:  9999,   // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.0000005", // $0.50/1M tokens
			Completion:     "0.0000025", // $2.50/1M tokens
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools"},
		Description:                 "NVIDIA's Nemotron Nano vision model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "nvidia/cosmos-reason2-8B",
		HuggingFaceID:    "nvidia/Cosmos-Reason2-8B",
		Name:             "NVIDIA: Cosmos Reason",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "fp8", // Question: What quantization are we running for each model?
		ContextLength:    8192,  // as per platform staging env
		MaxOutputLength:  9999,  // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.0000005",
			Completion:     "0.0000025",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"reasoning"},
		Description:                 "NVIDIA's Cosmos reasoning model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "nvidia/nemotron-3-nano-30b-a3b",
		HuggingFaceID:    "nvidia/NVIDIA-Nemotron-3-Nano-30B-A3B-Base-BF16",
		Name:             "NVIDIA: Nemotron 3",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "bf16", // Question: What quantization are we running for each model?
		ContextLength:    262144, // as per platform staging env
		MaxOutputLength:  9999,   // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.0000005",
			Completion:     "0.0000025",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "NVIDIA's Nemotron 3 large context model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "meta-llama/llama-3.1-8b-instruct",
		HuggingFaceID:    "meta-llama/Llama-3.1-8B-Instruct",
		Name:             "Meta: Llama 3.1 8B Instruct",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "bf16", // Question: What quantization are we running for each model?
		ContextLength:    131072, // as per platform staging env
		MaxOutputLength:  9999,   // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.0000005",
			Completion:     "0.0000025",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "Meta's Llama 3.1 8B instruction-tuned model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "openai/gpt-oss-120b",
		HuggingFaceID:    "openai/gpt-oss-120b",
		Name:             "OpenAI: GPT-OSS 120B",
		Created:          1700000000, // Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "bf16", // Question: What quantization are we running for each model?
		ContextLength:    128000, // as per platform staging env
		MaxOutputLength:  9999,   // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.000001",
			Completion:     "0.000005",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "OpenAI's open source 120B parameter model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
	{
		ID:               "google/gemma-3-27b-it",
		HuggingFaceID:    "google/gemma-3-27b-it",
		Name:             "Google: Gemma 3 27B IT",
		Created:          1700000000, //  Placeholder for created time
		InputModalities:  []string{"text"},
		OutputModalities: []string{"text"},
		Quantization:     "fp8", // Question: What quantization are we running for each model?
		ContextLength:    8192,  // as per platform staging env
		MaxOutputLength:  9999,  // Placeholder, need to ask team
		Pricing: Pricing{
			Prompt:         "0.000001",
			Completion:     "0.000005",
			Image:          "0",
			Request:        "0",
			InputCacheRead: "0",
		},
		SupportedSamplingParameters: []string{"temperature", "top_p", "stop", "max_tokens"},
		SupportedFeatures:           []string{"tools", "json_mode"},
		Description:                 "Google's Gemma 3 27B instruction-tuned model",
		Datacenters:                 []Datacenter{{CountryCode: "AU"}},
	},
}

//------------------------------------------------------------------------------------//

func main() {
	r := gin.Default()

	// OpenRouter provider model endpoint
	r.GET("/api/v1/models", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"data": models,
		})
	})

	r.Run(":8080")
}
