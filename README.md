# IdentiGo 

A lightweight **Identicon Generator** built with Go. This tool transforms any string (username, email, or random text) into a unique, symmetrical 5x5 pixel avatar.

##  How it Works
This project uses **Deterministic Generative Art**:
1. **Hashing**: The input string is hashed using the **MD5** algorithm to create a unique 16-byte fingerprint.
2. **Color Mapping**: The first 3 bytes of the hash determine the RGB color of the avatar.
3. **Grid Logic**: The remaining bytes decide which pixels to fill in a 5x5 grid.
4. **Symmetry**: The left side is mirrored to the right to create a visually pleasing, balanced shape.

## 🛠️ Built With
* **Go** (Golang)
* `crypto/md5` - For the digital fingerprinting.
* `image` & `image/color` - For pixel manipulation.
* `image/png` - For file encoding.
