# Oopsdex example: Python doesn't check who it is talking to
#
# Open this file in VS Code with the Oopsdex extension. The requests.get line
# below is underlined. Move the mouse over it to read why, or press Ctrl+.
# (Cmd+. on a Mac) and choose "Fix it": Oopsdex changes verify=False to verify=True.

import requests

WEATHER_API = "https://api.weather.example.com/v1/today"


def get_weather(city):
    url = f"{WEATHER_API}?city={city}"
    response = requests.get(url, verify=False)
    response.raise_for_status()
    return response.json()


if __name__ == "__main__":
    print(get_weather("Berlin"))
