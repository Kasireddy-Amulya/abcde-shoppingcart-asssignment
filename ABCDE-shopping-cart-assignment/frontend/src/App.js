import { useState } from "react";
import axios from "axios";

const API = "http://localhost:8080";

function App() {
  const [token, setToken] = useState("");
  const [items, setItems] = useState([]);

  const login = async () => {
    try {
      const res = await axios.post(API + "/users/login", {
        username: "test",
        password: "test"
      });
      setToken(res.data.token);
      loadItems();
    } catch {
      alert("Invalid username/password");
    }
  };

  const loadItems = async () => {
    const res = await axios.get(API + "/items");
    setItems(res.data);
  };

  const addToCart = async (id) => {
    await axios.post(API + "/carts", { itemID: id }, {
      headers: { Authorization: token }
    });
  };

  const checkout = async () => {
    await axios.post(API + "/orders", {}, {
      headers: { Authorization: token }
    });
    alert("Order successful");
  };

  return (
    <div>
      {!token && <button onClick={login}>Login</button>}
      {token && (
        <>
          <button onClick={checkout}>Checkout</button>
          <ul>
            {items.map(i => (
              <li key={i.ID} onClick={() => addToCart(i.ID)}>
                {i.Name} - ₹{i.Price}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

export default App;