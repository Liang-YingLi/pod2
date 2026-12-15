import requests
import traceback
import json

def tcsSendApiToMCS(payload):
    try:  
        URL = "http://localhost:3000/api/v1/midwareSystem/notify/deviceTaskCallback"
        response = requests.post(URL,data=json.dumps(payload))
        print("tcsDockingCompleted" + ":\n" + URL + "\n" + "payload:\n" + str(payload) + "response:\n" + str(response.text)+ "\n")
    except:
        print("tcsDockingCompleted" + "error:" + traceback.format_exc())


        
def rcsSendApiToMCS(payload):
    try:  
        URL = "http://localhost:3000/api/v1/rcs/agvService/agvCallback"
        response = requests.post(URL,data=json.dumps(payload))
        print("agvCallback" + ":\n" + URL + "\n" + "payload:\n" + str(payload) + "response:\n" + str(response.text)+ "\n")
    except:
        print("agvCallback" + "error:" + traceback.format_exc())



def rollerSendApiToMCS(payload):
    try:  
        # URL = "http://localhost:3000/platform/pi/rollerService/dockingCompleted"  deviceTaskCallback
        URL = "http://localhost:3000/api/v1/midwareSystem/notify/deviceTaskCallback"  
        response = requests.post(URL,data=json.dumps(payload))
        print("rollerDockingCompleted" + ":\n" + URL + "\n" + "payload:\n" + str(payload) + "response:\n" + str(response.text)+ "\n")
    except:
        print("rollerDockingCompleted" + "error:" + traceback.format_exc())


#设备状态发生变换通知MCS
def deviceStatusChange(payload):
    try:  
        URL = "http://localhost:3000/api/v1/tcs/portService/deviceStatusChange" 
        response = requests.post(URL,data=json.dumps(payload))
        print("deviceStatusChange" + ":\n" + URL + "\n" + "payload:\n" + str(payload) + "response:\n" + str(response.text)+ "\n")
    except:
        print("deviceStatusChange" + "error:" + traceback.format_exc())