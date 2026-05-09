# AI Response to Port 8080 Error

It looks like you are having trouble seeing the chat messages, so I am writing this here!

## The Problem
Your API failed to start because port **8080** is already being used by another application on your computer.

## The Solution (Run these in your terminal)

1. **Find what is using the port:**
   ```powershell
   netstat -ano | findstr :8080
   ```
   *Look at the number at the far right of the output. That is the **PID**.*

2. **Kill that process:**
   ```powershell
   taskkill /PID <YOUR_PID_HERE> /F
   ```
   *(Example: if the PID was 1234, run `taskkill /PID 1234 /F`)*

3. **Try starting the API again:**
   ```powershell
   go run ./cmd/api
   ```

## Next Steps
Once the API is running, go back to the root folder and start the frontend:
```powershell
pnpm dev:web
```
