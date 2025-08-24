import { useState, useEffect } from "react";

function App() {
  const [message, setMessage] = useState<string>("Loading...");

  useEffect(() => {
    const fetchData = async () => {
      try {
        const response = await fetch("http://localhost:8088/hello");
        const data = await response.text();
        setMessage(data);
      } catch (error) {
        console.error("Error fetching data:", error);
        setMessage("Failed to load message.");
      }
    };

    fetchData();
  }, []);

  return (
    <div>
      <h1>Go-React Hello World</h1>
      <p>{message}</p>
    </div>
  );
}

export default App;
