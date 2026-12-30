A Go service that connects [LetMeIn](https://github.com/ComputerScienceHouse/letmein) to Asterisk PBX.


```mermaid
graph LR
    A["LetMeIn"] --> B["LetMePBX"]
    B --> C["Asterisk/FreePBX"]
    C --> D["Desk Phones"]
    D --> C
    C --> B
    B --> A
```

```env
LMI_BROKER=
LMI_BROKER_PORT=1883
ARI_URL=
ARI_USER=letmein
ARI_PASS=
PHONE_ENDPOINTS=
```
