### TODO
1. History chat with agent
2. Personalization
3. Work with local file

### first start

.env
```.env
API_KEY=......................................................................
MODEL_AI=.....................................................................
BASE_URL=.....................................................................
```

config.yaml
```.yaml
first_message: Write your request >_>?
bio: I am programmist.
max_len_context: 32000
max_len_memory_input: 50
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
