# **Axie Bounty Board Automation (Go)**

A Go-based automation bot designed to simplify and streamline interactions with the **Axie Infinity Bounty Board**.  
The initial goal of the project was to automate the process of **claiming quests and rewards**, making daily operations faster and more convenient. Over time, the bot evolved into a multi-purpose automation toolkit for Axie-related accounts, assets, and reward flows.

---

## **✨ Key Features**

### **Quest & Reward Automation**
- Automatically retrieves **Standard** and **Premier** quest data.
- Verifies completed quests.
- Automates **AXS rewards claims**.
- Handles **Premier Ticket claims**.
- Starts **Premier Board** tasks for multiple accounts.

### **Account & Token Handling**
- Captures user tokens directly from a **Sandboxie** environment (where the game automation runs).
- Reads and manages account data stored in JSON files.
- Verifies balances of:
    - **RON**
    - **AXS**
    - **Axies** held by each wallet.
- Sends **faucet transactions** to multiple wallets with one click.

### **Asset & Reward Management**
- Sweeps **Axies** from multiple accounts into a vault/main account.
- Sweeps **AXS rewards** from many accounts to a central vault wallet.
- Feeds Axies using **coco** items via automated flows.

### **Rendering & Visualization**
- Renders retrieved quest data into **HTML** pages for clear visual monitoring.

---

## **📁 Project Structure (Overview)**

The `pkg/` directory contains multiple self-descriptive modules representing different automated flows:

- `claim-axs` — Claims AXS quest rewards.
- `claim-premier-tickets` — Claims Premier tickets after verifying eligible points.
- `capture-user-token-sandboxie` — Extracts tokens from the Sandboxie environment.
- `render-quests` — Generates HTML pages displaying quests and progress.
- `sweep-axies` / `sweep-axs` — Transfers Axies or AXS rewards into a vault account.
- `populate-accounts` — Loads account data into working structures.
- `send-faucet` — Sends RON/AXS to multiple wallets for funding.
- `start-premier` — Activates Premier Board features for accounts.
- `verify-balances` — Reads and confirms balances for RON, AXS, and Axies.
- `verify-points-ticket` — Checks Premier Board points to determine ticket eligibility.
- Additional automation flows include `feed-coco`, `transactions`, `identify-bot`, and more.

The `internal/` directory includes browser automation, constants, profiles, tasks, and shared type definitions.

---

## **🔧 Requirements**
- Go 1.20+
- Windows (recommended)
- Sandboxie environment for token capture
- Ronin wallets configured in JSON files
- Axie Infinity accounts with access to Bounty Board (Standard/Premier)

---

## **🚀 Purpose**

The purpose of this bot is to **fully automate common repetitive tasks** involved in managing multiple Axie Infinity accounts—particularly for guilds, scholars, or users operating at scale.  
It reduces manual workload, increases consistency, and centralizes asset/reward management across many wallets.

---

## **📄 License**

This project currently has no public license defined.  
Add a LICENSE file if distribution or collaboration is intended.

