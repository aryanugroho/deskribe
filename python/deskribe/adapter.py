import os
import json
import path
from typing import Optional, List, Dict, Any, Type
from fastapi import FastAPI
from pydantic import BaseModel

def schema(request: Optional[Type[BaseModel]] = None, response: Optional[Type[BaseModel]] = None):
    """
    Decorator for FastAPI routes to add Deskribe schema hints.
    
    Usage:
        @app.post("/orders")
        @deskribe.schema(request=CreateOrder, response=Order)
        async def create_order(item: CreateOrder): ...
    """
    def decorator(func):
        func._deskribe_schema = {
            "request": request.__name__ if request else "",
            "response": response.__name__ if response else ""
        }
        return func
    return decorator

def wrap(app: FastAPI) -> None:
    """
    Deskribe lifecycle hook for FastAPI.
    Call this after defining your FastAPI application.
    
    In scan mode (DESKRIBE_SCAN=true), it dumps all routes to .deskribe/api.json and exits.
    """
    if os.getenv("DESKRIBE_SCAN") != "true":
        return

    print("[Deskribe] Python Scan mode active — mapping FastAPI routes...")
    
    routes: List[Dict[str, Any]] = []
    
    for route in app.routes:
        if hasattr(route, "methods"):
            for method in route.methods:
                if method in ["GET", "POST", "PUT", "DELETE", "PATCH"]:
                    meta = {
                        "method": method,
                        "path": route.path
                    }
                    
                    # Capture @schema hints if present on the endpoint function
                    endpoint = getattr(route, "endpoint", None)
                    if endpoint and hasattr(endpoint, "_deskribe_schema"):
                        hints = endpoint._deskribe_schema
                        meta["request_schema"] = hints["request"]
                        meta["response_schema"] = hints["response"]
                    
                    routes.append(meta)

    out_dir = os.path.join(os.getcwd(), ".deskribe")
    if not os.path.exists(out_dir):
        os.makedirs(out_dir)

    payload = {
        "source": "fastapi",
        "spec": "openapi-3.x",
        "routes": routes
    }

    with open(os.path.join(out_dir, "api.json"), "w") as f:
        json.dump(payload, f, indent=2)

    print(f"[Deskribe] Successfully mapped {len(routes)} FastAPI routes to .deskribe/api.json")
    os._exit(0)
