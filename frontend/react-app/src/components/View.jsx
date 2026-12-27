import { useCallback, useEffect, useState } from "react";
import "./View.css";
import { useNavigate } from "react-router-dom";

function View() {
    const [polls, setPolls] = useState([]);
    const [loading, setLoading] = useState(true);
    const [error, setError] = useState("");
    const navigate = useNavigate();
    const [editPollId, setEditPollId] = useState(null);
    const [deletePollId, setDeletePollId] = useState(null);
    const [showModal, setShowModal] = useState(false);
    const [expandedPollId, setExpandedPollId] = useState(null);
    
    const [question, setQuestion] = useState("");
    const [options, setOptions] = useState(["", ""]);
    const [allowMultiple, setAllowMultiple] = useState(false);
    const [expiresAt, setExpiresAt] = useState("");

    const [creating, setCreating] = useState(false);
    const [createError, setCreateError] = useState("");

    // Fetch polls from backend
    const fetchPolls = useCallback(async () => {
        try {
            const response = await fetch("http://localhost:8000/api/view", {
                method: "GET",
                credentials: "include",
                
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || "Failed to fetch polls");
            }

            setPolls(data.polls || []);
            setError("");
        } catch (err) {
            setError(err.message);
        } finally {
            setLoading(false);
        }
    }, []);

    useEffect(() => {
        fetchPolls();
    }, [fetchPolls]);

    // Add a new option field
    function addOption() {
        setOptions([...options, ""]);
    }

    // Update an option
    function updateOption(index, value) {
        const updatedOptions = [...options];
        updatedOptions[index] = value;
        setOptions(updatedOptions);
    }

    // Remove an option
    function removeOption(index) {
        if (options.length <= 2) {
            setCreateError("A poll must have at least two options.");
            return;
        }

        setOptions(options.filter((_, i) => i !== index));
        setCreateError("");
    }

    // Reset form and close popup
    function closeModal() {
        setShowModal(false);
        setQuestion("");
        setOptions(["", ""]);
        setAllowMultiple(false);
        setExpiresAt("");
        setCreateError("");
        setEditPollId(null);
    }

    // Send new poll to Go backend
    async function handleCreatePoll(e) {
        e.preventDefault();
        setCreateError("");

        const cleanedOptions = options.map((option) => option.trim());

        if (!question.trim()) {
            setCreateError("Please enter a poll question.");
            return;
        }

        if (cleanedOptions.length < 2) {
            setCreateError("Please add at least two options.");
            return;
        }

        if (cleanedOptions.some((option) => option === "")) {
            setCreateError("Please fill in every option.");
            return;
        }

        const uniqueOptions = cleanedOptions.map((option) =>
            option.toLowerCase()
        );

        if (new Set(uniqueOptions).size !== uniqueOptions.length) {
            setCreateError("Duplicate options are not allowed.");
            return;
        }

        if (expiresAt && new Date(expiresAt) <= new Date()) {
            setCreateError("Expiry date must be in the future.");
            return;
        }

        try {
            setCreating(true);

            

            const pollData = {
                question: question.trim(),
                allow_multiple: allowMultiple,
                options: cleanedOptions,
                expires_at: expiresAt
                    ? new Date(expiresAt).toISOString()
                    : null,
            };

            const url = editPollId ? `http://localhost:8000/api/update/${editPollId}` : "http://localhost:8000/api/create";
            const response = await fetch(url, {
                method: editPollId ? "PUT" : "POST",
                credentials: "include",
                headers: {
                    "Content-Type": "application/json",
                    
                },
                body: JSON.stringify(pollData),
            });

            const data = await response.json();

            if (!response.ok) {
                throw new Error(data.error || "Poll creation failed.");
            }

            closeModal();

            // Refresh the polls list after successful creation
            await fetchPolls();

        } catch (err) {
            setCreateError(err.message);
        } finally {
            setCreating(false);
        }
    }

    if (loading) {
        return <h2 className="status">Loading your polls...</h2>;
    }

    if (error) {
        return <h2 className="error">{error}</h2>;
    }
    async function handleLogout() {
    await fetch("http://localhost:8000/logout", {
        method: "POST",
        credentials: "include",
    });

    navigate("/login", { replace: true });
}
function handleEditPoll(poll) {
    setEditPollId(poll.id);
    setQuestion(poll.question);

    setOptions(poll.options.map((option) => option.text));

    setAllowMultiple(poll.allow_multiple);
    setExpiresAt(poll.expires_at ? poll.expires_at.slice(0,16) : "");

    setCreateError("");
    setShowModal(true);
}

async function handleDeletePoll(pollId) {
    const confirmed = window.confirm("Are you sure you want to delete this poll?");
    if (!confirmed) {
        return;
    }
    try {
        const response = await fetch (`http://localhost:8000/api/delete/${pollId}`,
            {
                method: "DELETE",
                credentials: "include",
            }
        );
        const data =await response.json();
        if(!response.ok) {
            throw new Error(data.error || "Failed to delete poll");
        }
        setPolls((previousPolls) => previousPolls.filter((poll) => poll.id !== pollId));
    } catch(err) {
        alert(err.message);
    }
}

async function handleSharePoll(pollId) {
    const shareUrl = `${window.location.origin}/poll/${pollId}`;

    try {
        await navigator.clipboard.writeText(shareUrl);
        alert("Poll link copied successfully!");
    } catch (err) {
        alert("Unable to copy the poll link.");
    }
}

    return (
        <div className="polls-container">

            <div className="polls-header">
                <div>
                    <h1>My Polls</h1>
                    <p>You have created {polls.length} polls.</p>
                </div>

                <button
                    className="create-button"
                    onClick={() => setShowModal(true)}
                >
                    + Create Poll
                </button>
            </div>

            {/* Poll cards */}
            
{/* Poll cards */}
{polls.length === 0 ? (
    <div className="empty">
        <h2>No polls created yet!</h2>
        <p>Create your first poll to see it here.</p>
    </div>
) : (
    <div className="polls-grid">
        {polls.map((poll) => {
            const totalVotes = poll.options.reduce(
                (total, option) =>
                    total + (option.vote_count || 0),
                0
            );

            const isExpanded = expandedPollId === poll.id;

            return (
                <div className="poll-card" key={poll.id}>

                    {/* Clickable question */}
                    <button
                        type="button"
                        className="poll-question"
                        onClick={() =>
                            setExpandedPollId(
                                isExpanded ? null : poll.id
                            )
                        }
                    >
                        <span>{poll.question}</span>

                        <span className="expand-icon">
                            {isExpanded ? "▲" : "▼"}
                        </span>
                    </button>

                    {/* Expanded poll content */}
                    {isExpanded && (
                        <div className="poll-details">

                            <p className="created-date">
                                Created:{" "}
                                {new Date(
                                    poll.created_at
                                ).toLocaleDateString()}
                            </p>

                            {/* Poll options */}
                            {poll.options.map((option) => {
                                const votes = option.vote_count || 0;

                                const percentage =
                                    totalVotes === 0
                                        ? 0
                                        : (votes / totalVotes) * 100;

                                return (
                                    <div
                                        className="option"
                                        key={option.id}
                                    >
                                        <div className="option-info">
                                            <span>{option.text}</span>
                                            <span>{votes} votes</span>
                                        </div>

                                        <div className="progress-bg">
                                            <div
                                                className="progress-fill"
                                                style={{
                                                    width: `${percentage}%`,
                                                }}
                                            />
                                        </div>
                                    </div>
                                );
                            })}

                            <div className="total-votes">
                                Total votes: {totalVotes}
                            </div>

                            {/* Action buttons */}
                            <div className="poll-actions">

                                <button
                                    className="update-button"
                                    onClick={() => handleEditPoll(poll)}
                                >
                                    Update
                                </button>

                                <button
                                    className="delete-button"
                                    onClick={() =>
                                        handleDeletePoll(poll.id)
                                    }
                                >
                                    Delete
                                </button>

                                <button
                                    className="share-button"
                                    onClick={() =>
                                        handleSharePoll(poll.id)
                                    }
                                >
                                    Share
                                </button>

                            </div>
                        </div>
                    )}
                </div>
            );
        })}
    </div>
)}


            {/* Create Poll Popup */}
            {showModal && (
                <div className="modal-overlay">
                    <div className="modal">

                        <div className="modal-header">
                            <h2>{editPollId ? "Update Poll" : "Create a New Poll"}</h2>

                            <button
                                type="button"
                                className="close-button"
                                onClick={closeModal}
                            >
                                ×
                            </button>
                        </div>

                        <form onSubmit={handleCreatePoll}>

                            <label>Poll Question</label>

                            <input
                                type="text"
                                placeholder="Enter your question"
                                value={question}
                                onChange={(e) =>
                                    setQuestion(e.target.value)
                                }
                                required
                            />

                            <label>Poll Options</label>

                            {options.map((option, index) => (
                                <div className="option-input" key={index}>
                                    <input
                                        type="text"
                                        placeholder={`Option ${index + 1}`}
                                        value={option}
                                        onChange={(e) =>
                                            updateOption(index, e.target.value)
                                        }
                                        required
                                    />

                                    <button
                                        type="button"
                                        className="remove-option"
                                        onClick={() => removeOption(index)}
                                        disabled={options.length <= 2}
                                    >
                                        ×
                                    </button>
                                </div>
                            ))}

                            <button
                                type="button"
                                className="add-option"
                                onClick={addOption}
                            >
                                + Add another option
                            </button>

                            <div className="checkbox-row">
                                <input
                                    type="checkbox"
                                    id="allowMultiple"
                                    checked={allowMultiple}
                                    onChange={(e) =>
                                        setAllowMultiple(e.target.checked)
                                    }
                                />

                                <label htmlFor="allowMultiple">
                                    Allow multiple selections
                                </label>
                            </div>

                            <label>Expiry Date and Time (Optional)</label>

                            <input
                                type="datetime-local"
                                value={expiresAt}
                                onChange={(e) =>
                                    setExpiresAt(e.target.value)
                                }
                            />

                            {createError && (
                                <p className="error">{createError}</p>
                            )}

                            <button
                                type="submit"
                                className="submit-button"
                                disabled={creating}
                            >
                                {creating ? "Please Wait ..." : editPollId ? "Save Changes" : "Create Poll"}
                            </button>

                        </form>
                    </div>
                </div>
            )}
            <button onClick={handleLogout} className="logout-btn">
    Logout
</button>
        </div>
    );
}

export default View;
