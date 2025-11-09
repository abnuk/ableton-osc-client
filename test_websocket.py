#!/usr/bin/env python3
import asyncio
import websockets
import json

async def test_websocket():
    uri = "ws://localhost:8080/ws"
    print(f"Connecting to {uri}...")
    
    try:
        async with websockets.connect(uri) as websocket:
            print("✅ Connected to WebSocket!")
            print("Listening for events (press Ctrl+C to stop)...")
            print("-" * 60)
            
            event_count = 0
            async for message in websocket:
                event = json.loads(message)
                event_count += 1
                
                print(f"\n[Event #{event_count}]")
                print(f"Type: {event.get('type')}")
                print(f"Timestamp: {event.get('timestamp')}")
                print(f"Data: {json.dumps(event.get('data'), indent=2)}")
                print("-" * 60)
                
    except KeyboardInterrupt:
        print("\n\nStopped by user")
    except Exception as e:
        print(f"Error: {e}")

if __name__ == "__main__":
    print("WebSocket Event Monitor")
    print("=" * 60)
    asyncio.run(test_websocket())

