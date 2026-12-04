import re


# convert_proto_str_to_object convert input string to object
def convert_proto_str_to_object(s: str) -> object:
    pattern = r'(\w+):(?:([^\s"\']+)|["\']([^"\']*)["\'])'
    matches = re.findall(pattern, s)

    result = {}
    for key, unquoted_value, quoted_value in matches:
        result[key] = quoted_value if quoted_value else unquoted_value 
    return result


def strip_nul_bytes(obj):
    if isinstance(obj, str):
        return obj.replace("\x00", "")
    if isinstance(obj, list):
        return [strip_nul_bytes(item) for item in obj]
    if isinstance(obj, dict):
        return {strip_nul_bytes(k): strip_nul_bytes(v) for k, v in obj.items()}
    return obj



