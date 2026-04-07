from setuptools import setup, find_packages

setup(
    name="deskribe-python",
    version="1.0.0",
    packages=find_packages(),
    install_requires=[
        "fastapi>=0.100.0",
        "pydantic>=2.0.0"
    ],
    author="Deskribe",
    description="Deskribe Python adapter for automated FastAPI/Pydantic route mapping.",
    python_requires=">=3.9",
)
