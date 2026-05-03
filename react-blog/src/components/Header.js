import { Link } from "react-router-dom";
import "./Header.css";

const Header = () => (
  <header className="header">
    <h1><Link to="/">My react blog</Link></h1>
  </header>
);

export default Header;
