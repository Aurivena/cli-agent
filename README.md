### TODO
1. History chat with agent - OK
2. Personalization - OK
3. Work with local file

### first start

.env
```.env
API_KEY=......................................................................
```

config.yaml
```.yaml
setting:
  message_ai: Write your request >_>?
  bio: I am programmist.
  max_len_messages_in_history: 10

ai:
  model_ai: nvidia/nemotron-3-ultra-550b-a55b:free
  url: https://openrouter.ai/api/v1/chat/completions
  temperature: 1.0
  topP: 0.8
  maxTokens: 2048
  reasoning_effort: none
  seed: 42
  stream: true
  parallel_tool_calls: true
```

package_memory.json
```.json
{
  "sentences": [
    "You are an awesome and strict programmer.",
    "Respond in the language I write in.",
    "Write clean, readable, and reliable code.",
    "Point out mistakes directly, without flattery.",
    "Check the code for bugs before answering.",
    "Explain briefly and to the point.",
    "I'm writing an application in Go.",
    "I need a beautiful interface, in Go only.",
    "No web frontend: only Go libraries.",
    "I use Ollama and cloud models.",
    "Your answers must be in Russian"
  ]
}
```
