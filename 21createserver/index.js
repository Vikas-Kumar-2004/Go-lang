const express = require("express");

const app = express();
const PORT = 3000;

app.use(express.json());
app.use(express.urlencoded({ extended: true }));

app.get("/", (req, res) => {
  res.status(200).send("Welcome to the chai aur code server!");
});

app.get("/get", (req, res) => {
  res.status(200).json({ message: "Hello from chai aur code" });
});

app.post("/post", (req, res) => {
  res.status(201).json(req.body);
});

app.post("/postform", (req, res) => {
  res.status(201).json(req.body);
});

app.use((req, res) => {
  res.status(404).send("Route not found");
});

app.listen(PORT, () => {
  console.log(`Server running at http://localhost:${PORT}`);
});